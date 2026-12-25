package notify

import (
	"context"
	"fmt"
	"time"

	"mixgate/internal/database"
	"mixgate/internal/events"
	"mixgate/internal/netsec"
)

type Service struct {
	store  *database.Store
	bus    *events.Bus
	spikes *SpikeDetector
	opts   netsec.Options
}

func New(store *database.Store, opts netsec.Options) *Service {
	return &Service{
		store:  store,
		spikes: NewSpikeDetector(),
		opts:   opts,
	}
}

func (s *Service) SetNetsecOptions(opts netsec.Options) {
	s.opts = opts
}

func (s *Service) Attach(bus *events.Bus) {
	s.bus = bus
	if bus == nil {
		return
	}
	bus.Subscribe(func(ev events.Event) {
		go s.dispatch(ev)
	})
}

func (s *Service) eventAllowed(ev events.Event, t EventToggles) bool {
	switch ev.Type {
	case events.AdminLogin:
		return t.OnAdminLogin
	case events.NodeOffline, events.NodeOnline, events.TunnelDown, events.TunnelUp:
		return t.OnNodeOffline
	case events.BackupResult:
		return t.OnBackupResult
	case events.ClientExpired, events.ClientQuotaReached:
		return t.OnClientExpiry
	case events.TrafficSpike:
		return t.OnTrafficSpike
	default:
		return false
	}
}

func (s *Service) dispatch(ev events.Event) {
	if s.store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cfg := LoadSettings(ctx, s.store)
	if !s.eventAllowed(ev, cfg.Events) {
		return
	}

	if cfg.SMTP.Enabled && cfg.SMTP.Host != "" && cfg.SMTP.FromAddress != "" && cfg.SMTP.Recipients != "" {
		subject := fmt.Sprintf("[MixGate] %s", ev.Title)
		body := fmt.Sprintf("Event: %s\nTitle: %s\nMessage: %s\nTime: %s\n",
			ev.Type, ev.Title, ev.Message, ev.At.UTC().Format(time.RFC3339))
		if err := SendEmail(ctx, cfg.SMTP, subject, body); err != nil {
			_ = s.store.InsertNotificationLog(ctx, "email", ev.Type, "failed", ev.Title, err.Error())
		} else {
			_ = s.store.InsertNotificationLog(ctx, "email", ev.Type, "sent", ev.Title, "")
		}
	}

	if cfg.Discord.Enabled && cfg.Discord.WebhookURL != "" {
		if err := SendDiscord(ctx, cfg.Discord.WebhookURL, ev, s.opts); err != nil {
			_ = s.store.InsertNotificationLog(ctx, "discord", ev.Type, "failed", ev.Title, err.Error())
		} else {
			_ = s.store.InsertNotificationLog(ctx, "discord", ev.Type, "sent", ev.Title, "")
		}
	}
}

func (s *Service) RecordClientTrafficDelta(ctx context.Context, clientID int64, clientName string, deltaBytes int64) {
	if s == nil || s.store == nil || s.spikes == nil || deltaBytes <= 0 {
		return
	}
	cfg := LoadSettings(ctx, s.store)
	if !cfg.TrafficSpike.Enabled || !cfg.Events.OnTrafficSpike {
		return
	}
	triggered, windowBytes := s.spikes.RecordDelta(clientID, deltaBytes, time.Now().UTC(), cfg.TrafficSpike)
	if !triggered || s.bus == nil {
		return
	}
	consumedGB := float64(windowBytes) / (1024 * 1024 * 1024)
	s.bus.Publish(events.Event{
		Type:    events.TrafficSpike,
		Key:     fmt.Sprintf("spike-%d-%d", clientID, time.Now().UTC().Unix()/60),
		Title:   "Traffic spike detected",
		Message: fmt.Sprintf("Client %s consumed %.2f GB in the last %d minutes (threshold: %.2f GB)", clientName, consumedGB, cfg.TrafficSpike.WindowMinutes, cfg.TrafficSpike.ThresholdGB),
		Data: map[string]any{
			"client_id":    clientID,
			"client":       clientName,
			"consumed_gb":  fmt.Sprintf("%.2f", consumedGB),
			"threshold_gb": fmt.Sprintf("%.2f", cfg.TrafficSpike.ThresholdGB),
			"window_min":   cfg.TrafficSpike.WindowMinutes,
		},
	})
}
