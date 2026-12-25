package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mixgate/internal/events"
	"mixgate/internal/netsec"
)

func TestSMTPHeaderInjectionAndMessageBuild(t *testing.T) {
	if _, err := BuildSMTPMessage("alerts@example.com\r\nBcc: evil@attacker.tld", "MixGate", []string{"admin@example.com"}, "Hi", "Body"); err == nil {
		t.Fatalf("expected CRLF injection in from_address to fail")
	}
	if _, err := BuildSMTPMessage("alerts@example.com", "MixGate\nX-Injected: 1", []string{"admin@example.com"}, "Hi", "Body"); err == nil {
		t.Fatalf("expected CRLF injection in from_name to fail")
	}
	if _, err := BuildSMTPMessage("alerts@example.com", "MixGate", []string{"admin@example.com"}, "Hello\r\nBcc: evil@attacker.tld", "Body"); err == nil {
		t.Fatalf("expected CRLF injection in subject to fail")
	}
	if _, err := ParseRecipients("admin@example.com, bad\r\n@example.com"); err == nil {
		t.Fatalf("expected CRLF injection in recipients to fail")
	}

	msg, err := BuildSMTPMessage("alerts@example.com", "MixGate", []string{"admin@example.com", "ops@example.com"}, "[MixGate] Test", "Line 1\nLine 2")
	if err != nil {
		t.Fatalf("expected valid message, got error: %v", err)
	}
	s := string(msg)
	if !strings.Contains(s, "Subject: [MixGate] Test\r\n") || !strings.Contains(s, "Line 1\r\nLine 2\r\n") {
		t.Fatalf("unexpected formatted SMTP message:\n%s", s)
	}
}

func TestDiscordWebhookValidationAndEmbedFormatting(t *testing.T) {
	strict := netsec.Options{}
	invalidURLs := []string{
		"",
		"http://discord.com/api/webhooks/123/abc",
		"https://evil.example.com/api/webhooks/123/abc",
		"https://discord.com/not-webhooks/123/abc",
		"https://127.0.0.1/api/webhooks/123/abc",
		"https://169.254.169.254/api/webhooks/123/abc",
	}
	for _, raw := range invalidURLs {
		if err := ValidateDiscordWebhookURL(raw, strict); err == nil {
			t.Fatalf("expected %q to fail Discord webhook validation", raw)
		}
	}

	evCrit := events.Event{
		Type:    events.TrafficSpike,
		Title:   "Traffic spike detected",
		Message: "Client alice consumed 12.50 GB",
		Data:    map[string]any{"client": "alice", "consumed_gb": "12.50"},
		At:      time.Now().UTC(),
	}
	payload := BuildDiscordPayload(evCrit)
	if len(payload.Embeds) != 1 || payload.Embeds[0].Color != DiscordColorCritical {
		t.Fatalf("expected critical color embed, got %+v", payload)
	}

	var received DiscordPayload
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/webhooks/12345/secret" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	testOpts := netsec.Options{
		AllowLoopbackForTest: true,
		TLSConfig:            ts.Client().Transport.(*http.Transport).TLSClientConfig,
	}
	if err := SendDiscord(context.Background(), ts.URL+"/api/webhooks/12345/secret", evCrit, testOpts); err != nil {
		t.Fatalf("SendDiscord failed: %v", err)
	}
	if len(received.Embeds) != 1 || received.Embeds[0].Title != "Traffic spike detected" {
		t.Fatalf("unexpected Discord payload received: %+v", received)
	}
}

func TestSpikeDetectorThresholdAndCooldown(t *testing.T) {
	det := NewSpikeDetector()
	cfg := TrafficSpikeConfig{
		Enabled:         true,
		ThresholdGB:     10,
		WindowMinutes:   60,
		CooldownMinutes: 60,
	}
	t0 := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

	if triggered, _ := det.RecordDelta(42, 4<<30, t0, cfg); triggered {
		t.Fatalf("should not trigger at 4GB")
	}
	if triggered, _ := det.RecordDelta(42, 4<<30, t0.Add(10*time.Minute), cfg); triggered {
		t.Fatalf("should not trigger at 8GB")
	}
	if triggered, total := det.RecordDelta(42, 3<<30, t0.Add(20*time.Minute), cfg); !triggered || total != 11<<30 {
		t.Fatalf("expected trigger at 11GB, got triggered=%v total=%d", triggered, total)
	}
	if triggered, _ := det.RecordDelta(42, 5<<30, t0.Add(30*time.Minute), cfg); triggered {
		t.Fatalf("expected cooldown deduplication to suppress duplicate alert")
	}
	if triggered, _ := det.RecordDelta(42, 11<<30, t0.Add(85*time.Minute), cfg); !triggered {
		t.Fatalf("expected alert to fire again after cooldown elapsed")
	}
}
