package subserver

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"mixgate/internal/config"
	"mixgate/internal/crypto"
	"mixgate/internal/database"
	"mixgate/internal/nginxmgr"
)

func openResolveTestStore(t *testing.T) *database.Store {
	t.Helper()
	dir := t.TempDir()
	key, err := crypto.LoadOrCreateMasterKey("", filepath.Join(dir, "master.key"))
	if err != nil {
		t.Fatalf("load master key: %v", err)
	}
	enc, err := crypto.NewEncryptor(key)
	if err != nil {
		t.Fatalf("new encryptor: %v", err)
	}
	store, err := database.Open(filepath.Join(dir, "resolve_test.db"), enc)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestSubLinkOmitsSubPortWhenNginxSSLActive(t *testing.T) {
	ctx := context.Background()
	store := openResolveTestStore(t)
	cfg := &config.Config{
		PanelDomain: "panel.example.com",
		SubDomain:   "",
		PanelPort:   2053,
		SubPort:     2096,
		PublicIP:    "203.0.113.10",
	}

	certsDir := t.TempDir()
	for _, d := range []string{"panel.example.com", "sub.example.com"} {
		dir := filepath.Join(certsDir, d)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "fullchain.pem"), []byte("cert"), 0o644); err != nil {
			t.Fatalf("write cert: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "privkey.pem"), []byte("key"), 0o600); err != nil {
			t.Fatalf("write key: %v", err)
		}
	}

	sharedConf, err := nginxmgr.GenerateNginxConfig(nginxmgr.Config{
		PanelDomain: "panel.example.com",
		SubDomain:   "",
		PanelPort:   2053,
		SubPort:     2096,
		CertsDir:    certsDir,
	})
	if err != nil {
		t.Fatalf("GenerateNginxConfig shared: %v", err)
	}

	confFile := filepath.Join(t.TempDir(), "mixgate.conf")
	if err := os.WriteFile(confFile, []byte(sharedConf), 0o644); err != nil {
		t.Fatalf("write conf: %v", err)
	}
	origPath := nginxmgr.SitesEnabledPath
	nginxmgr.SitesEnabledPath = confFile
	t.Cleanup(func() { nginxmgr.SitesEnabledPath = origPath })

	if err := store.SetSetting(ctx, "panel_domain", "panel.example.com", false); err != nil {
		t.Fatalf("set panel_domain: %v", err)
	}
	if err := store.SetSetting(ctx, "sub_domain", "", false); err != nil {
		t.Fatalf("set sub_domain: %v", err)
	}
	if err := store.SetSetting(ctx, "ssl_mode", "acme", false); err != nil {
		t.Fatalf("set ssl_mode: %v", err)
	}

	if got := BaseURL(ctx, store, cfg); got != "https://panel.example.com" {
		t.Fatalf("shared-domain Nginx SSL BaseURL = %q, want %q", got, "https://panel.example.com")
	}
	if got := SubLink(ctx, store, cfg, "tok123"); got != "https://panel.example.com/sub/tok123" {
		t.Fatalf("shared-domain Nginx SSL SubLink = %q, want %q", got, "https://panel.example.com/sub/tok123")
	}

	splitConf, err := nginxmgr.GenerateNginxConfig(nginxmgr.Config{
		PanelDomain: "panel.example.com",
		SubDomain:   "sub.example.com",
		PanelPort:   2053,
		SubPort:     2096,
		CertsDir:    certsDir,
	})
	if err != nil {
		t.Fatalf("GenerateNginxConfig split: %v", err)
	}
	if err := os.WriteFile(confFile, []byte(splitConf), 0o644); err != nil {
		t.Fatalf("write split conf: %v", err)
	}
	if err := store.SetSetting(ctx, "sub_domain", "sub.example.com", false); err != nil {
		t.Fatalf("set sub_domain: %v", err)
	}

	if got := BaseURL(ctx, store, cfg); got != "https://sub.example.com" {
		t.Fatalf("split-domain Nginx SSL BaseURL = %q, want %q", got, "https://sub.example.com")
	}
	if got := SubLink(ctx, store, cfg, "tok456"); got != "https://sub.example.com/sub/tok456" {
		t.Fatalf("split-domain Nginx SSL SubLink = %q, want %q", got, "https://sub.example.com/sub/tok456")
	}
}

func TestSubLinkAppendsSubPortForDirectAccess(t *testing.T) {
	ctx := context.Background()
	store := openResolveTestStore(t)
	cfg := &config.Config{
		PanelDomain: "panel.example.com",
		SubDomain:   "",
		PanelPort:   2053,
		SubPort:     2096,
		PublicIP:    "203.0.113.10",
	}

	origPath := nginxmgr.SitesEnabledPath
	nginxmgr.SitesEnabledPath = filepath.Join(t.TempDir(), "nonexistent.conf")
	t.Cleanup(func() { nginxmgr.SitesEnabledPath = origPath })

	if err := store.SetSetting(ctx, "panel_domain", "panel.example.com", false); err != nil {
		t.Fatalf("set panel_domain: %v", err)
	}
	if err := store.SetSetting(ctx, "ssl_mode", "none", false); err != nil {
		t.Fatalf("set ssl_mode: %v", err)
	}

	if got := SubLink(ctx, store, cfg, "tok-http"); got != "http://panel.example.com:2096/sub/tok-http" {
		t.Fatalf("direct HTTP SubLink = %q, want %q", got, "http://panel.example.com:2096/sub/tok-http")
	}

	if err := store.SetSetting(ctx, "ssl_mode", "custom", false); err != nil {
		t.Fatalf("set ssl_mode custom: %v", err)
	}
	if got := SubLink(ctx, store, cfg, "tok-tls"); got != "https://panel.example.com:2096/sub/tok-tls" {
		t.Fatalf("direct TLS SubLink = %q, want %q", got, "https://panel.example.com:2096/sub/tok-tls")
	}
}
