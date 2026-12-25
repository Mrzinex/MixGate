package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mixgate/internal/nginxmgr"
)

func TestV093DisableNginxAndUnlockDomainEndpoint(t *testing.T) {
	_, store, handler, superPath, _ := setupPhase2Server(t)
	ctx := context.Background()

	confFile := filepath.Join(t.TempDir(), "mixgate.conf")
	sampleConf := "server {\n    listen 443 ssl http2;\n    server_name panel.v093.test;\n    location ^~ /sub/ {\n        proxy_pass http://127.0.0.1:2096;\n    }\n    location / {\n        proxy_pass http://127.0.0.1:2053;\n    }\n}\n"
	if err := os.WriteFile(confFile, []byte(sampleConf), 0o644); err != nil {
		t.Fatalf("write fake nginx conf: %v", err)
	}
	origSitesEnabled := nginxmgr.SitesEnabledPath
	nginxmgr.SitesEnabledPath = confFile
	t.Cleanup(func() { nginxmgr.SitesEnabledPath = origSitesEnabled })

	if err := store.SetSetting(ctx, "panel_domain", "panel.v093.test", false); err != nil {
		t.Fatalf("set panel_domain: %v", err)
	}
	if err := store.SetSetting(ctx, "sub_domain", "sub.v093.test", false); err != nil {
		t.Fatalf("set sub_domain: %v", err)
	}
	if err := store.SetSetting(ctx, "strict_domain_lock", "true", false); err != nil {
		t.Fatalf("set strict_domain_lock: %v", err)
	}
	if err := store.SetSetting(ctx, "ssl_mode", "acme", false); err != nil {
		t.Fatalf("set ssl_mode: %v", err)
	}

	reqBlocked := httptest.NewRequest(http.MethodGet, superPath+"/api/settings", nil)
	reqBlocked.Host = "198.51.100.10:2053"
	recBlocked := httptest.NewRecorder()
	handler.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusNotFound {
		t.Fatalf("expected direct IP access to return 404 while strict_domain_lock=true, got %d", recBlocked.Code)
	}

	loginReq := httptest.NewRequest(http.MethodPost, superPath+"/api/auth/login", strings.NewReader(`{"username":"super","password":"SuperPass123!"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginReq.Host = "panel.v093.test"
	loginRec := httptest.NewRecorder()
	handler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login failed (%d): %s", loginRec.Code, loginRec.Body.String())
	}
	cookies := loginRec.Result().Cookies()
	var loginResp struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	csrf := loginResp.CSRFToken

	disableReq := httptest.NewRequest(http.MethodPost, superPath+"/api/settings/nginx/disable", strings.NewReader(`{}`))
	disableReq.Header.Set("Content-Type", "application/json")
	disableReq.Header.Set("X-CSRF-Token", csrf)
	disableReq.Host = "panel.v093.test"
	for _, c := range cookies {
		disableReq.AddCookie(c)
	}
	disableRec := httptest.NewRecorder()
	handler.ServeHTTP(disableRec, disableReq)
	if disableRec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings/nginx/disable failed (%d): %s", disableRec.Code, disableRec.Body.String())
	}

	var resp struct {
		Status           string                 `json:"status"`
		StrictDomainLock bool                   `json:"strict_domain_lock"`
		SSLMode          string                 `json:"ssl_mode"`
		NginxActive      bool                   `json:"nginx_active"`
		EffectiveSubURL  string                 `json:"effective_sub_url"`
		Result           nginxmgr.DisableResult `json:"result"`
	}
	if err := json.Unmarshal(disableRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode disable response: %v", err)
	}
	if resp.Status != "disabled" || resp.StrictDomainLock || resp.SSLMode != "none" || resp.NginxActive {
		t.Fatalf("unexpected disable response: %+v", resp)
	}
	if !resp.Result.Disabled || !resp.Result.RemovedConfig {
		t.Fatalf("expected nginx site removal result, got %+v", resp.Result)
	}
	if !strings.HasPrefix(resp.EffectiveSubURL, "http://") {
		t.Fatalf("expected effective_sub_url to fall back to http://, got %q", resp.EffectiveSubURL)
	}
	if _, statErr := os.Stat(confFile); !os.IsNotExist(statErr) {
		t.Fatalf("expected nginx site file %s to be deleted", confFile)
	}
	if got := store.GetSettingOrDefault(ctx, "strict_domain_lock", ""); got != "false" {
		t.Fatalf("strict_domain_lock in DB = %q, want false", got)
	}
	if got := store.GetSettingOrDefault(ctx, "ssl_mode", ""); got != "none" {
		t.Fatalf("ssl_mode in DB = %q, want none", got)
	}

	reqUnblocked := httptest.NewRequest(http.MethodGet, superPath+"/api/settings", nil)
	reqUnblocked.Host = "198.51.100.10:2053"
	for _, c := range cookies {
		reqUnblocked.AddCookie(c)
	}
	recUnblocked := httptest.NewRecorder()
	handler.ServeHTTP(recUnblocked, reqUnblocked)
	if recUnblocked.Code != http.StatusOK {
		t.Fatalf("expected direct IP access to succeed after disable, got %d: %s", recUnblocked.Code, recUnblocked.Body.String())
	}
}
