package subserver

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"mixgate/internal/models"
)

func TestNormalizeThemeLegacyMapping(t *testing.T) {
	cases := map[string]string{
		"liquid-glass":    ThemeGlass,
		"aurora-neon":     ThemeGlass,
		"cyber-grid":      ThemeBento,
		"minimal-pearl":   ThemeMinimal,
		"obsidian-gold":   ThemeBento,
		"sunset-wave":     ThemeMobileApp,
		"linear-dark":     ThemeBento,
		"swiss-light":     ThemeMinimal,
		"ios-card":        ThemeMobileApp,
		"emerald-glass":   ThemeGlass,
		"minimal_light":   ThemeMinimal,
		"  Liquid-Glass ": ThemeGlass,
		"MOBILE_APP":      ThemeMobileApp,
		"":                ThemeBento,
		"unknown":         ThemeBento,
	}
	for in, want := range cases {
		if got := NormalizeTheme(in); got != want {
			t.Fatalf("NormalizeTheme(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsValidThemeKeysOnly(t *testing.T) {
	if len(BuiltinThemes) != 4 {
		t.Fatalf("expected 4 builtin templates, got %d", len(BuiltinThemes))
	}
	for _, key := range BuiltinThemes {
		if !IsValidTheme(key) || NormalizeTheme(key) != key {
			t.Fatalf("template %q must be valid and stable", key)
		}
	}
	for _, legacy := range []string{"liquid-glass", "linear-dark", "custom", ""} {
		if IsValidTheme(legacy) {
			t.Fatalf("theme %q should not be valid", legacy)
		}
	}
}

func fullItems() []models.ExportedConfigItem {
	return []models.ExportedConfigItem{
		{Label: "VLESS-Reality", Protocol: "vless", ShareURI: "vless://uuid-1@example.com:443?security=reality&type=tcp#VLESS-1"},
		{Label: "VMess-WS", Protocol: "vmess", ShareURI: "vmess://eyJ2IjoiMiIsIm5ldCI6IndzIn0="},
		{Label: "Trojan-TLS", Protocol: "trojan", ShareURI: "trojan://pass@example.com:443#Trojan-1"},
		sampleWireGuardItem(),
		{Label: "TG-1", Protocol: "mtproto", ShareURI: "tg://proxy?server=1.2.3.4&port=443&secret=ee1234"},
	}
}

func TestAllTemplatesRenderValidHTML(t *testing.T) {
	expiry := time.Now().UTC().Add(48 * time.Hour)
	limited := &models.Client{EmailOrName: "alice", SubToken: "tok123", Enabled: true, TrafficLimitBytes: 10 << 30, TrafficUsedBytes: 3 << 30, MaxDevices: 2, ExpiryTime: &expiry}
	unlimited := &models.Client{EmailOrName: "سارا", SubToken: "tok456", Enabled: true, MaxDevices: 1}
	for _, theme := range BuiltinThemes {
		for name, c := range map[string]*models.Client{"limited": limited, "unlimited": unlimited} {
			pv := buildPageViewFromData("https://sub.example.com/sub/"+c.SubToken, c, fullItems(), ViewSettings{Theme: theme, BrandTitle: "Acme", SupportURL: "https://t.me/support"})
			html, err := renderBuiltinHTML(pv)
			if err != nil {
				t.Fatalf("%s/%s: render failed: %v", theme, name, err)
			}
			for _, want := range []string{
				`data-theme="` + theme + `"`,
				"mg-qr-modal", "mg-toast", "lang-toggle", "mode-toggle", "prefers-reduced-motion",
				"v2rayng://install-config?", "hiddify://import/", "streisand://import/", "v2box://install-sub?", "happ://add/", "clash://install-config?",
				"data-os-tab=\"ios\"", "data-os-tab=\"android\"", "data-os-tab=\"windows\"", "data-os-tab=\"macos\"", "data-os-tab=\"linux\"",
				`data-acc-group="v2ray"`, `data-acc-group="wireguard"`, `data-acc-group="mtproto"`,
				"VLESS · Reality", "VMess · WS", ">Trojan<", "203.0.113.10:51820",
				"/wg/0.conf", "tg://proxy?", "Acme", "https://t.me/support", "mg_sub_mode", "mg_sub_lang", `"{n}"`,
			} {
				if !strings.Contains(html, want) {
					t.Fatalf("%s/%s: output missing %q", theme, name, want)
				}
			}
			for _, bad := range []string{"<!--", "cdn.", "googleapis", "unpkg", "jsdelivr", "<select", "<script src", "<link "} {
				if strings.Contains(html, bad) {
					t.Fatalf("%s/%s: output must not contain %q", theme, name, bad)
				}
			}
			if name == "limited" && !strings.Contains(html, "mg-countdown") {
				t.Fatalf("%s: expiry countdown missing", theme)
			}
			if name == "unlimited" {
				for _, want := range []string{"∞", `data-i18n="never"`} {
					if !strings.Contains(html, want) {
						t.Fatalf("%s: unlimited output missing %q", theme, want)
					}
				}
			}
		}
	}
}

func TestTemplatesAreStructurallyDistinct(t *testing.T) {
	c := &models.Client{EmailOrName: "bob", SubToken: "tok", Enabled: true, MaxDevices: 1}
	markers := map[string]string{
		ThemeBento:     `class="bento"`,
		ThemeGlass:     `class="aurora"`,
		ThemeMinimal:   `class="sw-wrap"`,
		ThemeMobileApp: `class="m-dock"`,
	}
	for theme, marker := range markers {
		html, err := renderBuiltinHTML(buildPageViewFromData("https://s.example/sub/tok", c, fullItems(), ViewSettings{Theme: theme}))
		if err != nil {
			t.Fatalf("%s: %v", theme, err)
		}
		if !strings.Contains(html, marker) {
			t.Fatalf("%s: missing structural marker %q", theme, marker)
		}
		for other, m := range markers {
			if other != theme && strings.Contains(html, m) {
				t.Fatalf("%s leaks structure of %s", theme, other)
			}
		}
	}
}

func TestExpiryStates(t *testing.T) {
	now := time.Now().UTC()
	soon := now.Add(30 * time.Hour)
	past := now.Add(-time.Hour)
	cases := []struct {
		name   string
		client models.Client
		kind   string
	}{
		{"days", models.Client{EmailOrName: "a", Enabled: true, ExpiryTime: &soon}, "days"},
		{"expired", models.Client{EmailOrName: "a", Enabled: true, ExpiryTime: &past}, "expired"},
		{"never", models.Client{EmailOrName: "a", Enabled: true}, "never"},
	}
	for _, tc := range cases {
		c := tc.client
		pv := buildPageViewFromData("https://s/sub/x", &c, nil, ViewSettings{})
		if pv.ExpiryKind != tc.kind {
			t.Fatalf("%s: ExpiryKind = %q, want %q", tc.name, pv.ExpiryKind, tc.kind)
		}
		if _, err := renderBuiltinHTML(pv); err != nil {
			t.Fatalf("%s: render failed: %v", tc.name, err)
		}
	}
}

func TestProtoBadge(t *testing.T) {
	cases := []struct{ kind, uri, want string }{
		{"vless", "vless://u@h:443?security=reality", "VLESS · Reality"},
		{"vless", "vless://u@h:443?type=ws&security=tls", "VLESS · WS"},
		{"vless", "vless://u@h:443?security=tls", "VLESS · TLS"},
		{"vmess", "vmess://eyJ2IjoiMiIsIm5ldCI6IndzIn0=", "VMess · WS"},
		{"trojan", "trojan://p@h:443", "Trojan"},
		{"hy2", "hy2://p@h:443", "Hysteria2"},
	}
	for _, tc := range cases {
		if got := protoBadge(tc.kind, tc.uri); got != tc.want {
			t.Fatalf("protoBadge(%q) = %q, want %q", tc.uri, got, tc.want)
		}
	}
}

func TestTemplatesCleanUTF8NoMojibake(t *testing.T) {
	c := &models.Client{EmailOrName: "سارا", SubToken: "tokutf8", Enabled: true, MaxDevices: 1}
	mojibake := []string{
		"\u0638\u067e",
		"\u0637\u00a7",
		"\u0637\u00b1",
		"\u0637\u00b3",
		"\u063a\u0152",
		"\u0637\u00a8",
		"\u0637\u00af",
		"\u0638\u02c6",
		"\u0622\u00b7",
		"\u00e2\u02c6",
		"\u00e2\u20ac",
		"\u00c3",
	}
	for _, theme := range BuiltinThemes {
		pv := buildPageViewFromData("https://sub.example.com/sub/"+c.SubToken, c, fullItems(), ViewSettings{Theme: theme, BrandTitle: "Acme"})
		html, err := renderBuiltinHTML(pv)
		if err != nil {
			t.Fatalf("%s: render failed: %v", theme, err)
		}
		if !utf8.ValidString(html) {
			t.Fatalf("%s: rendered HTML is not valid UTF-8", theme)
		}
		if !strings.Contains(html, "<head>\n<meta charset=\"UTF-8\">") {
			t.Fatalf("%s: missing <meta charset=\"UTF-8\"> as first tag inside <head>", theme)
		}
		if !strings.Contains(html, "فارسی") {
			t.Fatalf("%s: rendered HTML missing clean UTF-8 \"فارسی\"", theme)
		}
		for _, bad := range mojibake {
			if strings.Contains(html, bad) {
				t.Fatalf("%s: rendered HTML contains mojibake sequence %q", theme, bad)
			}
		}
	}
}