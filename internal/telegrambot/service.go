package telegrambot

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"mixgate/internal/backup"
	"mixgate/internal/database"
	"mixgate/internal/events"
	"mixgate/internal/models"
)

const (
	eventQueueCap  = 256
	eventWorkers   = 4
	enqueueTimeout = 100 * time.Millisecond
)

type Service struct {
	store    *database.Store
	hc       *http.Client
	version  string
	cooldown time.Duration
	now      func() time.Time

	mu        sync.Mutex
	lastAlert map[string]time.Time

	// Event queue + worker pool (replaces the unbounded `go HandleEvent`).
	eventQueue chan events.Event
	workersWG  sync.WaitGroup

	startOnce sync.Once
	stopOnce  sync.Once
	started   atomic.Bool
	stopCh    chan struct{}
	doneCh    chan struct{}
}

func New(store *database.Store, version string) *Service {
	s := &Service{
		store:      store,
		hc:         newHTTPClient(),
		version:    version,
		cooldown:   10 * time.Minute,
		now:        time.Now,
		lastAlert:  make(map[string]time.Time),
		eventQueue: make(chan events.Event, eventQueueCap),
		stopCh:     make(chan struct{}),
		doneCh:     make(chan struct{}),
	}
	for i := 0; i < eventWorkers; i++ {
		s.workersWG.Add(1)
		go s.eventWorker()
	}
	return s
}

func (s *Service) eventWorker() {
	defer s.workersWG.Done()
	for {
		select {
		case <-s.stopCh:
			return
		case e := <-s.eventQueue:
			s.HandleEvent(e)
		}
	}
}

func (s *Service) SetCooldown(d time.Duration) {
	s.mu.Lock()
	s.cooldown = d
	s.mu.Unlock()
}

func (s *Service) SetClock(fn func() time.Time) {
	s.mu.Lock()
	s.now = fn
	s.mu.Unlock()
}

// getNow reads the current clock safely. SetClock writes under the same mutex.
func (s *Service) getNow() time.Time {
	s.mu.Lock()
	fn := s.now
	s.mu.Unlock()
	return fn()
}

func (s *Service) Attach(bus *events.Bus) {
	bus.Subscribe(func(e events.Event) {
		select {
		case <-s.stopCh:
			return
		case s.eventQueue <- e:
		case <-time.After(enqueueTimeout):
			// Queue is saturated; drop the event instead of spawning an
			// unbounded goroutine. HandleEvent is idempotent (dedup + cooldown).
		}
	})
}

func (s *Service) alertEnabled(cfg Settings, eventType string) bool {
	switch eventType {
	case events.NodeOffline, events.NodeOnline:
		return cfg.AlertsNodeStatus
	case events.TunnelDown, events.TunnelUp:
		return cfg.AlertsTunnelStatus
	case events.SecurityBan:
		return cfg.AlertsSecurityBan
	case events.ClientExpired, events.ClientQuotaReached:
		return cfg.AlertsClientLimits
	default:
		return false
	}
}

func alertIcon(eventType string) string {
	switch eventType {
	case events.NodeOffline, events.TunnelDown:
		return "🚨"
	case events.NodeOnline, events.TunnelUp:
		return "✅"
	case events.SecurityBan:
		return "🛡"
	default:
		return "⚠️"
	}
}

func (s *Service) HandleEvent(e events.Event) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cfg := Load(ctx, s.store)
	if !cfg.Enabled || !s.alertEnabled(cfg, e.Type) {
		return
	}
	key := e.Key
	if key == "" {
		key = e.Title
	}
	dedupKey := e.Type + "|" + key

	s.mu.Lock()
	now := s.now()
	if last, ok := s.lastAlert[dedupKey]; ok && now.Sub(last) < s.cooldown {
		s.mu.Unlock()
		return
	}
	// Claim the slot optimistically so concurrent events don't race to send
	// the same alert. We'll roll back on failure (see below).
	s.lastAlert[dedupKey] = now
	for k, t := range s.lastAlert {
		if now.Sub(t) > 24*time.Hour {
			delete(s.lastAlert, k)
		}
	}
	s.mu.Unlock()

	text := fmt.Sprintf("%s <b>%s</b>\n%s\n<i>%s</i>", alertIcon(e.Type), html.EscapeString(e.Title), html.EscapeString(e.Message), html.EscapeString(e.At.UTC().Format("2006-01-02 15:04:05 UTC")))
	err := sendMessage(ctx, s.hc, cfg, text)
	s.logResult(ctx, e.Type, e.Title, err)
	if err != nil {
		// Delivery failed: release the cooldown slot so the next tick can
		// retry. This mirrors the "mark only after success" fix in Tick.
		s.mu.Lock()
		if t, ok := s.lastAlert[dedupKey]; ok && t.Equal(now) {
			delete(s.lastAlert, dedupKey)
		}
		s.mu.Unlock()
	}
}

func (s *Service) logResult(ctx context.Context, eventType, summary string, err error) {
	status := models.NotifyStatusSent
	errMsg := ""
	if err != nil {
		status = models.NotifyStatusFailed
		errMsg = err.Error()
	}
	_ = s.store.InsertNotificationLog(ctx, models.NotifyChannelTelegram, eventType, status, summary, errMsg)
}

func (s *Service) SendReport(ctx context.Context, persistSnapshot bool) error {
	cfg := Load(ctx, s.store)
	text, total, err := BuildReport(ctx, s.store, s.getNow())
	if err != nil {
		s.logResult(ctx, "report", "daily report", err)
		return err
	}
	err = sendMessage(ctx, s.hc, cfg, text)
	s.logResult(ctx, "report", "daily status report", err)
	if err == nil && persistSnapshot {
		_ = s.store.SetSetting(ctx, keyTrafficSnapshot, strconv.FormatInt(total, 10), false)
	}
	return err
}

func (s *Service) SendBackup(ctx context.Context) error {
	cfg := Load(ctx, s.store)
	passphrase := s.store.GetSettingOrDefault(ctx, KeyBackupPassphrase, "")
	res, err := backup.Create(ctx, s.store, passphrase)
	if err != nil {
		s.logResult(ctx, "backup", "encrypted backup", err)
		return err
	}
	caption := FormatBackupCaption(ctx, s.store, s.version, cfg.BackupTimezone, res)
	err = sendDocument(ctx, s.hc, cfg, res.Filename, res.Data, caption)
	s.logResult(ctx, "backup", res.Filename+" sha256:"+res.SHA256[:16], err)
	if err == nil {
		_ = s.store.SetSetting(ctx, keyLastBackupAt, s.getNow().UTC().Format(time.RFC3339), false)
	}
	return err
}

func (s *Service) sendExpiryReminders(ctx context.Context, cfg Settings, now time.Time) {
	if !cfg.AlertsClientLimits {
		return
	}
	today := now.UTC().Format("2006-01-02")
	if s.store.GetSettingOrDefault(ctx, keyLastExpiryReminderDate, "") == today {
		return
	}
	lastCheckRaw := s.store.GetSettingOrDefault(ctx, keyLastExpiryReminderCheck, "")
	if lastCheck, err := time.Parse(time.RFC3339, lastCheckRaw); err == nil && now.Sub(lastCheck) < 15*time.Minute {
		return
	}

	notices, err := s.store.ListClientsExpiringBetween(ctx, now, now.Add(72*time.Hour))
	if err != nil {
		s.logResult(ctx, "client_expiry_reminder", "upcoming client expirations", err)
		return
	}
	_ = s.store.SetSetting(ctx, keyLastExpiryReminderCheck, now.UTC().Format(time.RFC3339), false)
	if len(notices) == 0 {
		return
	}

	text := "<b>Client expiry reminder</b>\nThe following enabled clients expire within 3 days:\n"
	shown := 0
	for _, notice := range notices {
		name := []rune(notice.Name)
		if len(name) > 100 {
			name = append(name[:97], '.', '.', '.')
		}
		remaining := notice.ExpiryTime.Sub(now)
		days := int((remaining + 24*time.Hour - 1) / (24 * time.Hour))
		line := fmt.Sprintf("• <b>%s</b> — %d day(s)\n", html.EscapeString(string(name)), days)
		if len(text)+len(line)+64 > 3500 {
			break
		}
		text += line
		shown++
	}
	if shown < len(notices) {
		text += fmt.Sprintf("... and %d more\n", len(notices)-shown)
	}
	err = sendMessage(ctx, s.hc, cfg, text)
	s.logResult(ctx, "client_expiry_reminder", fmt.Sprintf("%d clients expiring", len(notices)), err)
	if err == nil {
		_ = s.store.SetSetting(ctx, keyLastExpiryReminderDate, today, false)
	}
}

func (s *Service) Tick(ctx context.Context) {
	cfg := Load(ctx, s.store)
	if !cfg.Enabled || !cfg.HasBotToken || len(cfg.ChatIDs) == 0 {
		return
	}
	now := s.getNow()
	s.sendExpiryReminders(ctx, cfg, now)

	if cfg.DailyReportEnabled {
		loc, err := ParseTimezone(cfg.DailyReportTimezone)
		h, m, cerr := ParseClock(cfg.DailyReportTime)
		if err == nil && cerr == nil {
			local := now.In(loc)
			today := local.Format("2006-01-02")
			scheduled := time.Date(local.Year(), local.Month(), local.Day(), h, m, 0, 0, loc)
			last := s.store.GetSettingOrDefault(ctx, keyLastReportDate, "")
			if !local.Before(scheduled) && last != today {
				if err := s.SendReport(ctx, true); err == nil {
					_ = s.store.SetSetting(ctx, keyLastReportDate, today, false)
				}
			}
		}
	}

	if cfg.AutoBackupEnabled || cfg.BackupEnabled {
		lastDate := s.store.GetSettingOrDefault(ctx, keyLastBackupDate, "")
		due, today, err := ShouldTriggerNightlyBackup(now, cfg.BackupTime, cfg.BackupTimezone, lastDate)
		if err == nil && due {
			if err := s.SendBackup(ctx); err == nil {
				_ = s.store.SetSetting(ctx, keyLastBackupDate, today, false)
			}
		}
	}
}

func (s *Service) Start() {
	s.startOnce.Do(func() {
		s.started.Store(true)
		go func() {
			defer close(s.doneCh)
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-s.stopCh:
					return
				case <-ticker.C:
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
					s.Tick(ctx)
					cancel()
				}
			}
		}()
	})
}

func (s *Service) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		if s.started.Load() {
			<-s.doneCh
		}
		s.workersWG.Wait()
	})
}
