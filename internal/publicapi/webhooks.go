package publicapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"mixgate/internal/database"
	"mixgate/internal/events"
	"mixgate/internal/models"
)

const (
	maxRetryAttempts = 10
	maxRetryDelay    = 30 * time.Second
)

type WebhookPayload struct {
	Event     string         `json:"event"`
	Title     string         `json:"title"`
	Message   string         `json:"message"`
	Data      map[string]any `json:"data"`
	Timestamp string         `json:"timestamp"`
}

type webhookJob struct {
	hook    models.Webhook
	event   string
	summary string
	body    []byte
}

type WebhookDispatcher struct {
	store *database.Store
	hc    *http.Client

	retryMu    sync.RWMutex
	maxRetries int
	baseDelay  time.Duration

	// enqueueMu serializes EnqueueEvent with Stop so that a job cannot slip
	// into the queue after workers have exited.
	enqueueMu sync.RWMutex

	queue    chan webhookJob
	wg       sync.WaitGroup
	stopOnce sync.Once
	stopped  atomic.Bool
	stopCh   chan struct{}
}

func NewWebhookDispatcher(store *database.Store, workers int) *WebhookDispatcher {
	if workers <= 0 {
		workers = 2
	}
	d := &WebhookDispatcher{
		store: store,
		hc: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				// Refuse to forward the MixGate signature to a different host.
				// Same-host redirects (e.g. http -> https) are allowed.
				if req.URL.Host != via[0].URL.Host {
					return fmt.Errorf("redirect to different host not allowed")
				}
				return nil
			},
		},
		maxRetries: 3,
		baseDelay:  300 * time.Millisecond,
		queue:      make(chan webhookJob, 256),
		stopCh:     make(chan struct{}),
	}
	for i := 0; i < workers; i++ {
		d.wg.Add(1)
		go d.worker()
	}
	return d
}

func (d *WebhookDispatcher) SetRetryPolicy(maxRetries int, baseDelay time.Duration) {
	if maxRetries < 1 {
		maxRetries = 1
	}
	if maxRetries > maxRetryAttempts {
		maxRetries = maxRetryAttempts
	}
	d.retryMu.Lock()
	d.maxRetries = maxRetries
	d.baseDelay = baseDelay
	d.retryMu.Unlock()
}

func (d *WebhookDispatcher) getRetryPolicy() (int, time.Duration) {
	d.retryMu.RLock()
	r, b := d.maxRetries, d.baseDelay
	d.retryMu.RUnlock()
	return r, b
}

func (d *WebhookDispatcher) Attach(bus *events.Bus) {
	if bus == nil {
		return
	}
	bus.Subscribe(func(e events.Event) {
		d.EnqueueEvent(e)
	})
}

func SignPayload(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (d *WebhookDispatcher) EnqueueEvent(e events.Event) {
	d.enqueueMu.RLock()
	defer d.enqueueMu.RUnlock()
	if d.stopped.Load() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	hooks, err := d.store.ListWebhooksForEvent(ctx, e.Type)
	cancel()
	if err != nil || len(hooks) == 0 {
		return
	}
	ts := e.At
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	payload := WebhookPayload{
		Event:     e.Type,
		Title:     e.Title,
		Message:   e.Message,
		Data:      e.Data,
		Timestamp: ts.UTC().Format(time.RFC3339),
	}
	if payload.Data == nil {
		payload.Data = map[string]any{}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	for _, hook := range hooks {
		job := webhookJob{
			hook:    hook,
			event:   e.Type,
			summary: fmt.Sprintf("%s -> %s", e.Type, hook.Name),
			body:    body,
		}
		select {
		case <-d.stopCh:
			return
		case d.queue <- job:
		case <-time.After(100 * time.Millisecond):
			// Queue is saturated: drop this delivery instead of spawning an
			// unbounded goroutine. Workers will drain the backlog.
			// Use a fresh context: the outer one has already been cancelled.
			recCtx, recCancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = d.store.InsertNotificationLog(recCtx, models.NotifyChannelWebhook, e.Type, models.NotifyStatusFailed, job.summary, "queue full: dropped")
			recCancel()
		}
	}
}

func (d *WebhookDispatcher) SendTest(ctx context.Context, hook models.Webhook) (int, error) {
	payload := WebhookPayload{
		Event:     "webhook.test",
		Title:     "MixGate Webhook Test",
		Message:   "Test webhook delivery from MixGate Panel",
		Data:      map[string]any{"webhook_id": hook.ID, "webhook_name": hook.Name},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	return d.deliverWithContext(ctx, webhookJob{
		hook:    hook,
		event:   "webhook.test",
		summary: fmt.Sprintf("webhook.test -> %s", hook.Name),
		body:    body,
	})
}

func (d *WebhookDispatcher) worker() {
	defer d.wg.Done()
	for {
		select {
		case <-d.stopCh:
			for {
				select {
				case job := <-d.queue:
					d.deliver(job)
				default:
					return
				}
			}
		case job := <-d.queue:
			d.deliver(job)
		}
	}
}

func (d *WebhookDispatcher) deliver(job webhookJob) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = d.deliverWithContext(ctx, job)
}

// parseRetryAfter parses an HTTP Retry-After header value. The header can be
// either a number of seconds or an HTTP-date (RFC 7231).
func parseRetryAfter(s string) (time.Duration, bool) {
	if s == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(s); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(s); err == nil {
		d := time.Until(t)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

// computeBackoff returns base * 2^(attempt-1), capped at maxRetryDelay.
// Never overflows.
func computeBackoff(base time.Duration, attempt int) time.Duration {
	if base <= 0 || attempt <= 0 {
		return 0
	}
	// Cap the starting value so doubling cannot overflow.
	if base > maxRetryDelay {
		return maxRetryDelay
	}
	d := base
	for i := 1; i < attempt; i++ {
		// Check before multiplying: if d is already over half the cap,
		// one more doubling would exceed it (or overflow).
		if d > maxRetryDelay/2 {
			return maxRetryDelay
		}
		d *= 2
		if d >= maxRetryDelay {
			return maxRetryDelay
		}
	}
	return d
}

func (d *WebhookDispatcher) deliverWithContext(ctx context.Context, job webhookJob) (int, error) {
	sig := SignPayload(job.hook.Secret, job.body)
	var lastStatus int
	var lastErr error

	attempts, baseDelay := d.getRetryPolicy()
	if attempts < 1 {
		attempts = 1
	}

	// delayNext allows a Retry-After header from the server to override the
	// computed exponential backoff for the next iteration.
	var delayNext time.Duration

	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			delay := computeBackoff(baseDelay, attempt)
			if delayNext > delay {
				delay = delayNext
			}
			delayNext = 0
			if delay > 0 {
				timer := time.NewTimer(delay)
				select {
				case <-ctx.Done():
					if !timer.Stop() {
						select {
						case <-timer.C:
						default:
						}
					}
					lastErr = ctx.Err()
					return lastStatus, lastErr
				case <-timer.C:
				}
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, job.hook.URL, bytes.NewReader(job.body))
		if err != nil {
			lastErr = err
			break
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "MixGate-Webhook/0.6")
		req.Header.Set("X-MixGate-Event", job.event)
		req.Header.Set("X-MixGate-Signature", sig)

		resp, err := d.hc.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		// Drain the body but cap the read so a misbehaving server cannot
		// stream forever. Draining also lets the connection be reused.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
		_ = resp.Body.Close()
		lastStatus = resp.StatusCode

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			lastErr = nil
			break
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			break
		}
		// Honour the server's Retry-After hint for 429 and 5xx responses.
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if d, ok := parseRetryAfter(ra); ok && d > 0 {
				delayNext = d
			}
		}
	}

	recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	errStr := ""
	notifyStatus := models.NotifyStatusSent
	if lastErr != nil {
		errStr = lastErr.Error()
		notifyStatus = models.NotifyStatusFailed
	}
	_ = d.store.RecordWebhookDelivery(recCtx, job.hook.ID, lastStatus, errStr)
	_ = d.store.InsertNotificationLog(recCtx, models.NotifyChannelWebhook, job.event, notifyStatus, job.summary, errStr)
	return lastStatus, lastErr
}

func (d *WebhookDispatcher) Stop() {
	d.stopOnce.Do(func() {
		// Wait for any in-flight EnqueueEvent calls to finish before closing
		// stopCh. New calls will see stopped=true and return immediately.
		d.enqueueMu.Lock()
		d.stopped.Store(true)
		close(d.stopCh)
		d.enqueueMu.Unlock()
	})
	d.wg.Wait()
}