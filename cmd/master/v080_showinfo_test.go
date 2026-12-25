package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestShowInfoSchemeAndNoSecrets(t *testing.T) {
	cfg := testCLIConfig(t)

	var out bytes.Buffer
	if err := runCLI(cfg, []string{"init-config", "--panel-port", "28053", "--sub-port", "28096"}, &out); err != nil {
		t.Fatalf("init-config failed: %v", err)
	}

	out.Reset()
	if err := runCLI(cfg, []string{"show-info"}, &out); err != nil {
		t.Fatalf("show-info http failed: %v", err)
	}
	httpOut := out.String()
	if !strings.Contains(httpOut, "http://198.51.100.5:28053/") {
		t.Fatalf("expected http scheme URL in show-info:\n%s", httpOut)
	}
	if !strings.Contains(httpOut, "Service Status") || !strings.Contains(httpOut, "SSL Status") {
		t.Fatalf("expected Service Status and SSL Status in show-info:\n%s", httpOut)
	}
	if strings.Contains(httpOut, "$argon2id$") {
		t.Fatalf("show-info leaked password hash")
	}

	store, err := openStoreForCLI(cfg)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	ctx := context.Background()
	_ = store.SetSetting(ctx, "panel_domain", "panel.mixgate.test", false)
	_ = store.SetSetting(ctx, "ssl_mode", "acme", false)
	_ = store.Close()

	out.Reset()
	if err := runCLI(cfg, []string{"show-info"}, &out); err != nil {
		t.Fatalf("show-info https failed: %v", err)
	}
	httpsOut := out.String()
	if !strings.Contains(httpsOut, "https://panel.mixgate.test:28053/") {
		t.Fatalf("expected https scheme URL when TLS enabled:\n%s", httpsOut)
	}
	if !strings.Contains(httpsOut, "SSL Status    : acme") {
		t.Fatalf("expected acme SSL status in show-info:\n%s", httpsOut)
	}

	store2, err := openStoreForCLI(cfg)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	_ = store2.SetSetting(ctx, "panel_domain", "", false)
	_ = store2.SetSetting(ctx, "ssl_mode", "none", false)
	_ = store2.Close()

	origDetect := detectPublicIPv4Fn
	t.Cleanup(func() { detectPublicIPv4Fn = origDetect })

	cfg.PanelDomain = ""
	cfg.PublicIP = "127.0.0.1"
	detectPublicIPv4Fn = func() string { return "203.0.113.42" }
	out.Reset()
	if err := runCLI(cfg, []string{"show-info"}, &out); err != nil {
		t.Fatalf("show-info detected public ip failed: %v", err)
	}
	detectedOut := out.String()
	if !strings.Contains(detectedOut, "http://203.0.113.42:28053/") {
		t.Fatalf("expected detected public IPv4 URL in show-info:\n%s", detectedOut)
	}
	if strings.Contains(detectedOut, "http://127.0.0.1:") {
		t.Fatalf("show-info must never display 127.0.0.1 as panel URL:\n%s", detectedOut)
	}

	cfg.PublicIP = ""
	detectPublicIPv4Fn = func() string { return "" }
	out.Reset()
	if err := runCLI(cfg, []string{"show-info"}, &out); err != nil {
		t.Fatalf("show-info placeholder fallback failed: %v", err)
	}
	placeholderOut := out.String()
	if !strings.Contains(placeholderOut, "http://<SERVER_IP>:28053/") {
		t.Fatalf("expected <SERVER_IP> placeholder when no non-loopback IP exists:\n%s", placeholderOut)
	}
	if strings.Contains(placeholderOut, "http://127.0.0.1:") {
		t.Fatalf("show-info must not fall back to 127.0.0.1:\n%s", placeholderOut)
	}
}
