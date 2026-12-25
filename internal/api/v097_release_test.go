package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"mixgate/internal/models"
	"mixgate/internal/notify"
)

func TestV097NotifyConfigEncryptionAndRedaction(t *testing.T) {
	srv, store, handler, superPath, _ := setupPhase2Server(t)
	srv.SetAllowLoopbackForTest(true)
	cookies, csrf := loginSession(t, handler, superPath, "super", "SuperPass123!")

	putRec := doAuthedJSON(handler, http.MethodPut, superPath+"/api/settings/notifications/config", cookies, csrf, map[string]any{
		"smtp": map[string]any{
			"enabled":      true,
			"host":         "smtp.example.com",
			"port":         587,
			"username":     "alerts@example.com",
			"password":     "SuperSecretSMTPPass!99",
			"from_address": "alerts@example.com",
			"from_name":    "MixGate",
			"recipients":   "admin@example.com",
			"encryption":   "starttls",
		},
		"discord": map[string]any{
			"enabled":     true,
			"webhook_url": "https://127.0.0.1:8443/api/webhooks/123456789/SuperSecretTokenXYZ",
		},
		"events": map[string]any{
			"on_admin_login":   true,
			"on_node_offline":  true,
			"on_backup_result": true,
			"on_client_expiry": true,
			"on_traffic_spike": true,
		},
		"traffic_spike": map[string]any{
			"enabled":          true,
			"threshold_gb":     15,
			"window_minutes":   60,
			"cooldown_minutes": 45,
		},
	})
	if putRec.Code != http.StatusOK {
		t.Fatalf("put notify config failed: %d %s", putRec.Code, putRec.Body.String())
	}
	if strings.Contains(putRec.Body.String(), "SuperSecretSMTPPass!99") || strings.Contains(putRec.Body.String(), "SuperSecretTokenXYZ") {
		t.Fatalf("PUT response leaked secrets: %s", putRec.Body.String())
	}

	getRec := doAuthedJSON(handler, http.MethodGet, superPath+"/api/settings/notifications/config", cookies, csrf, nil)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get notify config failed: %d %s", getRec.Code, getRec.Body.String())
	}
	if strings.Contains(getRec.Body.String(), "SuperSecretSMTPPass!99") || strings.Contains(getRec.Body.String(), "SuperSecretTokenXYZ") {
		t.Fatalf("GET response leaked secrets: %s", getRec.Body.String())
	}
	var gotResp struct {
		Config notify.Settings `json:"config"`
	}
	_ = json.Unmarshal(getRec.Body.Bytes(), &gotResp)
	if !gotResp.Config.SMTP.HasPassword || gotResp.Config.SMTP.Password != "" {
		t.Fatalf("expected redacted SMTP password, got %+v", gotResp.Config.SMTP)
	}
	if !gotResp.Config.Discord.HasWebhookURL || gotResp.Config.Discord.WebhookURL != "" || !strings.Contains(gotResp.Config.Discord.WebhookURLMasked, "****") {
		t.Fatalf("expected masked Discord webhook URL, got %+v", gotResp.Config.Discord)
	}

	rawLoaded := notify.LoadSettings(context.Background(), store)
	if rawLoaded.SMTP.Password != "SuperSecretSMTPPass!99" || !strings.Contains(rawLoaded.Discord.WebhookURL, "SuperSecretTokenXYZ") {
		t.Fatalf("expected secrets encrypted and decryptable via store")
	}

	preserveRec := doAuthedJSON(handler, http.MethodPut, superPath+"/api/settings/notifications/config", cookies, csrf, map[string]any{
		"smtp": map[string]any{
			"enabled":      true,
			"host":         "smtp.example.com",
			"port":         587,
			"username":     "alerts@example.com",
			"password":     "",
			"from_address": "alerts@example.com",
			"from_name":    "MixGate",
			"recipients":   "admin@example.com",
			"encryption":   "starttls",
		},
		"discord": map[string]any{
			"enabled":     true,
			"webhook_url": "",
		},
		"events":        gotResp.Config.Events,
		"traffic_spike": gotResp.Config.TrafficSpike,
	})
	if preserveRec.Code != http.StatusOK {
		t.Fatalf("preserve secrets update failed: %d %s", preserveRec.Code, preserveRec.Body.String())
	}
	reloaded := notify.LoadSettings(context.Background(), store)
	if reloaded.SMTP.Password != "SuperSecretSMTPPass!99" || !strings.Contains(reloaded.Discord.WebhookURL, "SuperSecretTokenXYZ") {
		t.Fatalf("blank secret update should preserve existing secrets")
	}
}

func TestV097BootstrapScriptsIncludeNonFatalBBR(t *testing.T) {
	for _, role := range []string{models.NodeRoleMix, models.NodeRoleMixel} {
		script := renderAgentBootstrapScript(role, "https://panel.example.com:2053", "tok-123", "v0.9.7", "")
		for _, want := range []string{
			"enable_bbr()",
			"/etc/sysctl.d/99-mixgate-bbr.conf",
			"net.core.default_qdisc = fq",
			"net.ipv4.tcp_congestion_control = bbr",
			"modprobe tcp_bbr 2>/dev/null || true",
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("bootstrap script for %s missing %q", role, want)
			}
		}
	}
}
