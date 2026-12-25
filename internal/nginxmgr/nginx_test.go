package nginxmgr

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateNginxConfigWithStrictDomainLockAndSSL(t *testing.T) {
	leDir := t.TempDir()
	panelDir := filepath.Join(leDir, "panel.example.com")
	if err := os.MkdirAll(panelDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	_ = os.WriteFile(filepath.Join(panelDir, "fullchain.pem"), []byte("cert"), 0o644)
	_ = os.WriteFile(filepath.Join(panelDir, "privkey.pem"), []byte("key"), 0o600)

	conf, err := GenerateNginxConfig(Config{
		PanelDomain:      "panel.example.com",
		SubDomain:        "sub.example.com",
		PanelPort:        2053,
		SubPort:          2096,
		StrictDomainLock: true,
		LetsEncryptDir:   leDir,
	})
	if err != nil {
		t.Fatalf("GenerateNginxConfig failed: %v", err)
	}

	for _, want := range []string{
		"listen 80 default_server;",
		"listen 443 ssl default_server;",
		"server_name _;",
		"return 444;",
		"server_name panel.example.com;",
		"proxy_pass http://127.0.0.1:2053;",
		"ssl_certificate " + filepath.Join(panelDir, "fullchain.pem") + ";",
		"server_name sub.example.com;",
		"location ^~ /sub/ {",
		"proxy_pass http://127.0.0.1:2096;",
		"return 404;",
	} {
		if !strings.Contains(conf, want) {
			t.Fatalf("generated nginx config missing %q:\n%s", want, conf)
		}
	}
	for _, forbidden := range []string{
		"proxy_pass http://127.0.0.1:2096/sub/;",
		"proxy_pass http://127.0.0.1:2096/;",
	} {
		if strings.Contains(conf, forbidden) {
			t.Fatalf("generated nginx config must not contain %q:\n%s", forbidden, conf)
		}
	}

	if _, err := GenerateNginxConfig(Config{PanelDomain: "bad domain; {}"}); err == nil {
		t.Fatal("expected invalid domain to be rejected")
	}
}

func TestGenerateNginxConfigWithManagedCertsAndACMEWebroot(t *testing.T) {
	certsDir := t.TempDir()
	panelDir := filepath.Join(certsDir, "panel.mixgate.io")
	if err := os.MkdirAll(panelDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	_ = os.WriteFile(filepath.Join(panelDir, "fullchain.pem"), []byte("cert"), 0o644)
	_ = os.WriteFile(filepath.Join(panelDir, "privkey.pem"), []byte("key"), 0o600)

	conf, err := GenerateNginxConfig(Config{
		PanelDomain:      "panel.mixgate.io",
		PanelPort:        2053,
		StrictDomainLock: true,
		CertsDir:         certsDir,
		ACMEWebroot:      "/var/www/mixgate-acme",
	})
	if err != nil {
		t.Fatalf("GenerateNginxConfig failed: %v", err)
	}
	for _, want := range []string{
		"listen 80 default_server;",
		"return 444;",
		"location /.well-known/acme-challenge/ {",
		"root /var/www/mixgate-acme;",
		"return 301 https://$host$request_uri;",
		"listen 443 ssl http2;",
		"ssl_certificate " + filepath.Join(panelDir, "fullchain.pem") + ";",
	} {
		if !strings.Contains(conf, want) {
			t.Fatalf("expected %q in config:\n%s", want, conf)
		}
	}

	chalConf, err := GenerateACMEChallengeConfig([]string{"panel.mixgate.io", "sub.mixgate.io"}, "/var/www/mixgate-acme")
	if err != nil {
		t.Fatalf("GenerateACMEChallengeConfig failed: %v", err)
	}
	if !strings.Contains(chalConf, "server_name panel.mixgate.io sub.mixgate.io;") || !strings.Contains(chalConf, "root /var/www/mixgate-acme;") {
		t.Fatalf("unexpected challenge config:\n%s", chalConf)
	}
}

func TestGenerateNginxConfigSharedDomainRoutesSubToSubPort(t *testing.T) {
	certsDir := t.TempDir()
	panelDir := filepath.Join(certsDir, "panel.example.com")
	if err := os.MkdirAll(panelDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(panelDir, "fullchain.pem"), []byte("cert"), 0o644); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(filepath.Join(panelDir, "privkey.pem"), []byte("key"), 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}

	cfg := Config{
		PanelDomain:      "panel.example.com",
		SubDomain:        "",
		PanelPort:        2053,
		SubPort:          2096,
		StrictDomainLock: true,
		CertsDir:         certsDir,
	}
	conf, err := GenerateNginxConfig(cfg)
	if err != nil {
		t.Fatalf("GenerateNginxConfig failed: %v", err)
	}

	var sslBlock string
	for _, blk := range strings.Split(conf, "server {") {
		if strings.Contains(blk, "listen 443 ssl http2;") && strings.Contains(blk, "server_name panel.example.com;") {
			sslBlock = blk
			break
		}
	}
	if sslBlock == "" {
		t.Fatalf("expected 443 ssl server block for panel.example.com:\n%s", conf)
	}

	for _, want := range []string{
		"location ^~ /sub/ {",
		"proxy_pass http://127.0.0.1:2096;",
		"proxy_set_header Host $host;",
		"proxy_set_header X-Real-IP $remote_addr;",
		"proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;",
		"proxy_set_header X-Forwarded-Proto $scheme;",
		"location / {",
		"proxy_pass http://127.0.0.1:2053;",
	} {
		if !strings.Contains(sslBlock, want) {
			t.Fatalf("shared-domain 443 block missing %q:\n%s", want, sslBlock)
		}
	}
	for _, forbidden := range []string{
		"proxy_pass http://127.0.0.1:2096/;",
		"proxy_pass http://127.0.0.1:2096/sub/;",
	} {
		if strings.Contains(sslBlock, forbidden) {
			t.Fatalf("shared-domain 443 block must not contain %q:\n%s", forbidden, sslBlock)
		}
	}
	if strings.Index(sslBlock, "location ^~ /sub/ {") > strings.Index(sslBlock, "location / {") {
		t.Fatalf("expected location ^~ /sub/ before location / in shared-domain 443 block:\n%s", sslBlock)
	}

	dryRes, err := ApplyNginxConfig(context.Background(), cfg, "", true)
	if err != nil {
		t.Fatalf("ApplyNginxConfig dryRun failed: %v", err)
	}
	if dryRes.ConfigPreview != conf {
		t.Fatalf("dry-run preview diverged from GenerateNginxConfig")
	}
}

func TestGenerateNginxConfigSplitDomainSSL(t *testing.T) {
	certsDir := t.TempDir()
	for _, d := range []string{"panel.example.com", "sub.example.com"} {
		dir := filepath.Join(certsDir, d)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "fullchain.pem"), []byte("cert"), 0o644); err != nil {
			t.Fatalf("write cert %s: %v", d, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "privkey.pem"), []byte("key"), 0o600); err != nil {
			t.Fatalf("write key %s: %v", d, err)
		}
	}

	conf, err := GenerateNginxConfig(Config{
		PanelDomain: "panel.example.com",
		SubDomain:   "sub.example.com",
		PanelPort:   2053,
		SubPort:     2096,
		CertsDir:    certsDir,
	})
	if err != nil {
		t.Fatalf("GenerateNginxConfig failed: %v", err)
	}

	var panelSSLBlock, subSSLBlock string
	for _, blk := range strings.Split(conf, "server {") {
		if strings.Contains(blk, "listen 443 ssl http2;") && strings.Contains(blk, "server_name panel.example.com;") {
			panelSSLBlock = blk
		}
		if strings.Contains(blk, "listen 443 ssl http2;") && strings.Contains(blk, "server_name sub.example.com;") {
			subSSLBlock = blk
		}
	}
	if panelSSLBlock == "" || subSSLBlock == "" {
		t.Fatalf("expected 443 ssl blocks for both domains:\n%s", conf)
	}
	if strings.Contains(panelSSLBlock, "location ^~ /sub/") {
		t.Fatalf("split-domain panel block should not contain /sub/ location:\n%s", panelSSLBlock)
	}
	if !strings.Contains(panelSSLBlock, "proxy_pass http://127.0.0.1:2053;") {
		t.Fatalf("split-domain panel block missing panel proxy_pass:\n%s", panelSSLBlock)
	}
	for _, want := range []string{
		"location ^~ /sub/ {",
		"proxy_pass http://127.0.0.1:2096;",
		"proxy_set_header Host $host;",
		"proxy_set_header X-Real-IP $remote_addr;",
		"proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;",
		"proxy_set_header X-Forwarded-Proto $scheme;",
		"return 404;",
	} {
		if !strings.Contains(subSSLBlock, want) {
			t.Fatalf("split-domain sub 443 block missing %q:\n%s", want, subSSLBlock)
		}
	}
	for _, forbidden := range []string{
		"proxy_pass http://127.0.0.1:2096/;",
		"proxy_pass http://127.0.0.1:2096/sub/;",
	} {
		if strings.Contains(subSSLBlock, forbidden) {
			t.Fatalf("split-domain sub 443 block must not contain %q:\n%s", forbidden, subSSLBlock)
		}
	}

	confFile := filepath.Join(t.TempDir(), "mixgate.conf")
	if err := os.WriteFile(confFile, []byte(conf), 0o644); err != nil {
		t.Fatalf("write conf: %v", err)
	}
	orig := SitesEnabledPath
	SitesEnabledPath = confFile
	t.Cleanup(func() { SitesEnabledPath = orig })

	if !HasActiveHTTPSForDomain("panel.example.com") {
		t.Fatal("expected HasActiveHTTPSForDomain true for panel.example.com")
	}
	if !HasActiveHTTPSForDomain("sub.example.com") {
		t.Fatal("expected HasActiveHTTPSForDomain true for sub.example.com")
	}
	if HasActiveHTTPSForDomain("other.example.com") {
		t.Fatal("expected HasActiveHTTPSForDomain false for other.example.com")
	}
}

func TestDisableNginxConfigRemovesSiteAndRestoresState(t *testing.T) {
	confFile := filepath.Join(t.TempDir(), "mixgate.conf")
	sample := "server {\n    listen 443 ssl http2;\n    server_name panel.example.com;\n    location / {\n        proxy_pass http://127.0.0.1:2053;\n    }\n}\n"
	if err := os.WriteFile(confFile, []byte(sample), 0o644); err != nil {
		t.Fatalf("write conf: %v", err)
	}
	orig := SitesEnabledPath
	SitesEnabledPath = confFile
	t.Cleanup(func() { SitesEnabledPath = orig })

	if !IsNginxHTTPProxyActive() {
		t.Fatal("expected IsNginxHTTPProxyActive true before disable")
	}

	res, err := DisableNginxConfig(context.Background())
	if err != nil {
		t.Fatalf("DisableNginxConfig failed: %v", err)
	}
	if !res.Disabled || !res.RemovedConfig {
		t.Fatalf("expected Disabled=true and RemovedConfig=true, got %+v", res)
	}
	if _, statErr := os.Stat(confFile); !os.IsNotExist(statErr) {
		t.Fatalf("expected %s to be removed, stat err=%v", confFile, statErr)
	}
	if IsNginxHTTPProxyActive() {
		t.Fatal("expected IsNginxHTTPProxyActive false after disable")
	}

	res2, err := DisableNginxConfig(context.Background())
	if err != nil {
		t.Fatalf("second DisableNginxConfig failed: %v", err)
	}
	if !res2.Disabled || res2.RemovedConfig {
		t.Fatalf("expected idempotent disable with RemovedConfig=false, got %+v", res2)
	}
}
