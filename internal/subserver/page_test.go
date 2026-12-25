package subserver

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mixgate/internal/config"
	"mixgate/internal/models"
)

type stubExporter struct {
	items []models.ExportedConfigItem
}

func (e stubExporter) ExportClient(_ context.Context, _ *models.Client) ([]models.ExportedConfigItem, error) {
	return e.items, nil
}

func sampleWireGuardItem() models.ExportedConfigItem {
	return models.ExportedConfigItem{
		Label:    "WG-Main",
		Protocol: "wireguard",
		Filename: "alice-wg.conf",
		Content:  "[Interface]\nPrivateKey = privkey123\nAddress = 10.7.0.2/32\nMTU = 1420\n\n[Peer]\nPublicKey = pubkey456\nEndpoint = 203.0.113.10:51820\nAllowedIPs = 0.0.0.0/0",
	}
}

func TestHTMLSubscriptionMultiProtocolAccordions(t *testing.T) {
	expiry := time.Now().UTC().Add(72 * time.Hour)
	client := &models.Client{
		EmailOrName:       "alice",
		SubToken:          "tok-multi",
		Enabled:           true,
		TrafficLimitBytes: 20 << 30,
		TrafficUsedBytes:  2 << 30,
		MaxDevices:        3,
		ExpiryTime:        &expiry,
	}
	items := []models.ExportedConfigItem{
		{Label: "VLESS-Reality", Protocol: "vless", ShareURI: "vless://uuid-1@example.com:443?security=reality#VLESS-1"},
		{Label: "VMess-WS", Protocol: "vmess", ShareURI: "vmess://eyJ2IjoiMiJ9"},
		{Label: "Trojan-TLS", Protocol: "trojan", ShareURI: "trojan://pass@example.com:443#Trojan-1"},
		{Label: "Hysteria2", Protocol: "hysteria2", ShareURI: "hy2://pass@example.com:8443#HY2-1"},
		sampleWireGuardItem(),
	}

	pv := buildPageViewFromData("https://sub.example.com/sub/tok-multi", client, items, ViewSettings{Theme: ThemeLinearDark})
	if len(pv.ConfigGroups) != 2 {
		t.Fatalf("expected 2 populated groups, got %d", len(pv.ConfigGroups))
	}
	if pv.ConfigGroups[0].Key != "v2ray" || pv.ConfigGroups[0].Count != 4 || !pv.ConfigGroups[0].Expanded {
		t.Fatalf("unexpected first group: %+v", pv.ConfigGroups[0])
	}
	if pv.ConfigGroups[1].Key != "wireguard" || pv.ConfigGroups[1].Count != 1 || pv.ConfigGroups[1].Expanded {
		t.Fatalf("unexpected second group: %+v", pv.ConfigGroups[1])
	}

	wantAll := strings.Join([]string{
		"vless://uuid-1@example.com:443?security=reality#VLESS-1",
		"vmess://eyJ2IjoiMiJ9",
		"trojan://pass@example.com:443#Trojan-1",
		"hy2://pass@example.com:8443#HY2-1",
	}, "\n")
	if pv.AllConfigsText != wantAll {
		t.Fatalf("AllConfigsText mismatch:\ngot:\n%s\nwant:\n%s", pv.AllConfigsText, wantAll)
	}
	if strings.Contains(pv.AllConfigsText, "[Interface]") {
		t.Fatal("AllConfigsText must exclude multi-line WireGuard .conf blocks when URI configs exist")
	}

	html, err := renderBuiltinHTML(pv)
	if err != nil {
		t.Fatalf("renderBuiltinHTML failed: %v", err)
	}

	for _, want := range []string{
		`data-acc-group="v2ray"`,
		`data-acc-group="wireguard"`,
		`aria-expanded="true" aria-controls="acc-panel-v2ray"`,
		`aria-expanded="false" aria-controls="acc-panel-wireguard"`,
		`class="acc-body hidden" id="acc-panel-wireguard"`,
		`<span class="acc-count">4</span>`,
		`<span class="acc-count">1</span>`,
		`data-copy="all-configs-payload"`,
		`data-copy="group-copy-v2ray"`,
		`data-copy="group-copy-wireguard"`,
		`data-stop-toggle="1"`,
		`data-i18n="copy_all_configs"`,
		`data-i18n="download_conf"`,
		`https://sub.example.com/sub/tok-multi/wg/0.conf`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered HTML missing %q", want)
		}
	}

	for _, absent := range []string{
		`data-acc-group="mtproto"`,
		`data-acc-group="classic"`,
		`id="acc-panel-mtproto"`,
		`id="acc-panel-classic"`,
	} {
		if strings.Contains(html, absent) {
			t.Fatalf("rendered HTML must not contain empty category marker %q", absent)
		}
	}
}

func TestHTMLSubscriptionWireGuardOnlyCopyAll(t *testing.T) {
	client := &models.Client{
		EmailOrName: "wg-user",
		SubToken:    "tok-wg",
		Enabled:     true,
	}
	wg := sampleWireGuardItem()
	pv := buildPageViewFromData("https://sub.example.com/sub/tok-wg", client, []models.ExportedConfigItem{wg}, ViewSettings{})

	if len(pv.ConfigGroups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(pv.ConfigGroups))
	}
	if pv.ConfigGroups[0].Key != "wireguard" || !pv.ConfigGroups[0].Expanded {
		t.Fatalf("expected wireguard group expanded by default when it is the only group: %+v", pv.ConfigGroups[0])
	}
	if pv.AllConfigsText != strings.TrimSpace(wg.Content) {
		t.Fatalf("WireGuard-only AllConfigsText mismatch:\ngot:\n%s\nwant:\n%s", pv.AllConfigsText, strings.TrimSpace(wg.Content))
	}

	html, err := renderBuiltinHTML(pv)
	if err != nil {
		t.Fatalf("renderBuiltinHTML failed: %v", err)
	}
	for _, absent := range []string{`data-acc-group="v2ray"`, `data-acc-group="mtproto"`, `data-acc-group="classic"`} {
		if strings.Contains(html, absent) {
			t.Fatalf("rendered HTML must omit empty category %q", absent)
		}
	}
}

func TestHTMLSubscriptionMTProtoAndClassicCategories(t *testing.T) {
	client := &models.Client{
		EmailOrName: "all-proto",
		SubToken:    "tok-all",
		Enabled:     true,
	}
	items := []models.ExportedConfigItem{
		{Label: "TG-1", Protocol: "mtproto", ShareURI: "tg://proxy?server=1.2.3.4&port=443&secret=ee1234"},
		{Label: "TG-2", Protocol: "mtproto", ShareURI: "https://t.me/proxy?server=1.2.3.4&port=443&secret=ee5678"},
		{Label: "SOCKS5", Protocol: "socks", ShareURI: "socks://user:pass@1.2.3.4:1080#SOCKS"},
		{Label: "OpenVPN", Protocol: "openvpn", Filename: "client.ovpn", Content: "client\ndev tun\nproto udp"},
	}

	pv := buildPageViewFromData("https://sub.example.com/sub/tok-all", client, items, ViewSettings{})
	if len(pv.ConfigGroups) != 2 {
		t.Fatalf("expected 2 groups (mtproto, classic), got %d", len(pv.ConfigGroups))
	}
	if pv.ConfigGroups[0].Key != "mtproto" || pv.ConfigGroups[0].Count != 2 || !pv.ConfigGroups[0].Expanded {
		t.Fatalf("unexpected mtproto group: %+v", pv.ConfigGroups[0])
	}
	if pv.ConfigGroups[1].Key != "classic" || pv.ConfigGroups[1].Count != 2 || pv.ConfigGroups[1].Expanded {
		t.Fatalf("unexpected classic group: %+v", pv.ConfigGroups[1])
	}

	html, err := renderBuiltinHTML(pv)
	if err != nil {
		t.Fatalf("renderBuiltinHTML failed: %v", err)
	}
	for _, want := range []string{
		`data-acc-group="mtproto"`,
		`data-acc-group="classic"`,
		`data-i18n="open">Open in Telegram`,
		`https://sub.example.com/sub/tok-all/ovpn`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered HTML missing %q", want)
		}
	}
	for _, absent := range []string{`data-acc-group="v2ray"`, `data-acc-group="wireguard"`} {
		if strings.Contains(html, absent) {
			t.Fatalf("rendered HTML must omit empty category %q", absent)
		}
	}
}

func TestRawNonBrowserSubscriptionUnchanged(t *testing.T) {
	ctx := context.Background()
	store := openResolveTestStore(t)

	adminID, err := store.CreateAdmin(ctx, &models.Admin{
		Username:     "root",
		PasswordHash: "hash",
		Role:         models.RoleSuperAdmin,
		CustomPath:   "/mg-root",
		Enabled:      true,
	})
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	nodeID, err := store.CreateNode(ctx, &models.Node{
		NodeUUID: "node-sub-raw",
		Name:     "Local Node",
		Host:     "203.0.113.10",
		Status:   "online",
	})
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	inboundID, err := store.CreateInbound(ctx, &models.Inbound{
		NodeID:       nodeID,
		Tag:          "vless-in",
		Protocol:     "vless",
		Engine:       "xray",
		ListenPort:   443,
		SettingsJSON: "{}",
		Enabled:      true,
	})
	if err != nil {
		t.Fatalf("create inbound: %v", err)
	}
	subToken := "tok-raw-check"
	if _, err := store.CreateClient(ctx, &models.Client{
		AdminID:     adminID,
		InboundID:   inboundID,
		EmailOrName: "sub-raw-user",
		SubToken:    subToken,
		ConfigJSON:  "{}",
		Enabled:     true,
	}); err != nil {
		t.Fatalf("create client: %v", err)
	}

	items := []models.ExportedConfigItem{
		{Label: "VLESS-1", Protocol: "vless", ShareURI: "vless://11111111-2222-3333-4444-555555555555@example.com:443#VLESS-1"},
		{Label: "Trojan-1", Protocol: "trojan", ShareURI: "trojan://secret@example.com:443#Trojan-1"},
		sampleWireGuardItem(),
	}

	srv := New(Options{
		Host:     "127.0.0.1",
		Port:     2096,
		Store:    store,
		Config:   &config.Config{PublicIP: "203.0.113.10", SubPort: 2096},
		Exporter: stubExporter{items: items},
	})

	wantPlain := strings.Join([]string{
		"vless://11111111-2222-3333-4444-555555555555@example.com:443#VLESS-1",
		"trojan://secret@example.com:443#Trojan-1",
		wireGuardConfToURI(sampleWireGuardItem()),
	}, "\n")

	for _, ua := range []string{"v2rayNG/1.8.23", "HiddifyNext/2.0", "Streisand/1.6", "sing-box/1.9", "ClashMeta/1.18"} {
		req := httptest.NewRequest(http.MethodGet, "/sub/"+subToken, nil)
		req.Header.Set("User-Agent", ua)
		req.Header.Set("Accept", "*/*")
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("UA %s: status = %d, want 200", ua, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
			t.Fatalf("UA %s: content-type = %q, want text/plain", ua, ct)
		}
		decoded, err := base64.StdEncoding.DecodeString(rec.Body.String())
		if err != nil {
			t.Fatalf("UA %s: base64 decode failed: %v", ua, err)
		}
		if string(decoded) != wantPlain {
			t.Fatalf("UA %s: decoded body mismatch:\ngot:\n%s\nwant:\n%s", ua, string(decoded), wantPlain)
		}
		if strings.Contains(string(decoded), "<html") || strings.Contains(string(decoded), "acc-item") {
			t.Fatalf("UA %s: raw subscription must never contain HTML", ua)
		}
	}

	rawReq := httptest.NewRequest(http.MethodGet, "/sub/"+subToken+"?format=raw", nil)
	rawRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rawRec, rawReq)
	if rawRec.Code != http.StatusOK {
		t.Fatalf("format=raw status = %d, want 200", rawRec.Code)
	}
	if rawRec.Body.String() != wantPlain {
		t.Fatalf("format=raw mismatch:\ngot:\n%s\nwant:\n%s", rawRec.Body.String(), wantPlain)
	}

	htmlReq := httptest.NewRequest(http.MethodGet, "/sub/"+subToken, nil)
	htmlReq.Header.Set("User-Agent", "Mozilla/5.0")
	htmlReq.Header.Set("Accept", "text/html,application/xhtml+xml")
	htmlRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(htmlRec, htmlReq)
	if htmlRec.Code != http.StatusOK {
		t.Fatalf("browser HTML status = %d, want 200", htmlRec.Code)
	}
	if ct := htmlRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("browser HTML content-type = %q, want text/html", ct)
	}
	if !strings.Contains(htmlRec.Body.String(), `data-acc-group="v2ray"`) || !strings.Contains(htmlRec.Body.String(), `data-acc-group="wireguard"`) {
		t.Fatal("browser HTML response missing expected protocol accordions")
	}
}
