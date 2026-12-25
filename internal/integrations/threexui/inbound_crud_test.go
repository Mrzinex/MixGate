package threexui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildInboundPayloadVLESSOmitsEmptyFallbacksAndBlocksKernelWG(t *testing.T) {
	if _, err := BuildInboundPayload("wireguard", "wg0", 51820, "", 0, 0, true, nil, "", ""); err == nil {
		t.Fatalf("expected wireguard to be rejected on 3x-UI")
	}

	raw := json.RawMessage(`{"network":"raw","security":"reality","decryption":"none","fallbacks":[],"reality_dest":"www.microsoft.com:443"}`)
	req, err := BuildInboundPayload("vless", "DE-VLESS", 443, "", 10<<30, 0, true, raw, "", "")
	if err != nil {
		t.Fatalf("BuildInboundPayload vless failed: %v", err)
	}
	if req.Protocol != "vless" || req.Port != 443 || req.Remark != "DE-VLESS" {
		t.Fatalf("unexpected payload header: %+v", req)
	}
	if strings.Contains(req.Settings, "fallbacks") {
		t.Fatalf("VLESS settings must omit empty fallbacks array: %s", req.Settings)
	}
	if !strings.Contains(req.StreamSettings, `"security":"reality"`) {
		t.Fatalf("expected reality streamSettings, got: %s", req.StreamSettings)
	}
}

func Test3xUIInboundCRUDV3AndV2(t *testing.T) {
	for _, tc := range []struct {
		name     string
		authMode string
		apiGen   string
	}{
		{name: "v3_bearer", authMode: "bearer_token", apiGen: "v3_modern"},
		{name: "v2_cookie", authMode: "cookie_login", apiGen: "v2_legacy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stored Inbound
			loggedIn := false
			ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/xui/login" {
					loggedIn = true
					http.SetCookie(w, &http.Cookie{Name: "3x-ui", Value: "sess-v2"})
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
					return
				}
				if tc.authMode == "bearer_token" {
					if r.Header.Get("Authorization") != "Bearer tok-v3" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
				} else if !loggedIn {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}

				switch r.URL.Path {
				case "/xui/panel/api/inbounds/add":
					var req AddInboundRequest
					_ = json.NewDecoder(r.Body).Decode(&req)
					stored = Inbound{
						ID:             7,
						Remark:         req.Remark,
						Enable:         req.Enable,
						Port:           req.Port,
						Protocol:       req.Protocol,
						Settings:       req.Settings,
						StreamSettings: req.StreamSettings,
						Sniffing:       req.Sniffing,
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": stored})
				case "/xui/panel/api/inbounds/get/7":
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": stored})
				case "/xui/panel/api/inbounds/update/7":
					var req AddInboundRequest
					_ = json.NewDecoder(r.Body).Decode(&req)
					stored.Remark = req.Remark
					stored.Enable = req.Enable
					stored.Port = req.Port
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": stored})
				case "/xui/panel/api/inbounds/del/7":
					stored = Inbound{}
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
				default:
					http.NotFound(w, r)
				}
			}))
			defer ts.Close()

			sum := sha256.Sum256(ts.Certificate().Raw)
			pin := hex.EncodeToString(sum[:])

			cli, err := NewClient(Config{
				BaseURL:              ts.URL,
				BasePath:             "/xui",
				AuthMode:             tc.authMode,
				BearerToken:          "tok-v3",
				Username:             "admin",
				Password:             "pass123",
				TLSMode:              "pin",
				PinnedSHA256:         pin,
				APIGeneration:        tc.apiGen,
				AllowLoopbackForTest: true,
			})
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			ctx := context.Background()
			added, err := cli.AddInbound(ctx, AddInboundRequest{
				Remark:         "test-vless",
				Enable:         true,
				Port:           8443,
				Protocol:       "vless",
				Settings:       `{"clients":[],"decryption":"none"}`,
				StreamSettings: `{"network":"tcp","security":"none"}`,
				Sniffing:       `{"enabled":true}`,
			})
			if err != nil || added.ID != 7 {
				t.Fatalf("AddInbound failed: %v %+v", err, added)
			}

			updated, err := cli.UpdateInbound(ctx, 7, AddInboundRequest{
				Remark:         "test-vless-2",
				Enable:         false,
				Port:           8444,
				Protocol:       "vless",
				Settings:       `{"clients":[],"decryption":"none"}`,
				StreamSettings: `{"network":"tcp","security":"none"}`,
				Sniffing:       `{"enabled":true}`,
			})
			if err != nil || updated.Remark != "test-vless-2" || updated.Enable {
				t.Fatalf("UpdateInbound failed: %v %+v", err, updated)
			}

			if err := cli.DeleteInbound(ctx, 7); err != nil {
				t.Fatalf("DeleteInbound failed: %v", err)
			}
		})
	}
}
