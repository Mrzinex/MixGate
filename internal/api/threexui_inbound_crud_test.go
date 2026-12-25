package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"mixgate/internal/crypto"
	"mixgate/internal/integrations/threexui"
	"mixgate/internal/models"
)

func Test3xUIRemoteInboundCRUDAndRBAC(t *testing.T) {
	var mu sync.Mutex
	inbounds := map[int64]threexui.Inbound{}
	var nextID int64 = 10

	mock3x := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer xui-secret-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/panel/api/inbounds/list":
			list := make([]threexui.Inbound, 0, len(inbounds))
			for _, inb := range inbounds {
				list = append(list, inb)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": list})
		case "/panel/api/inbounds/add":
			var req threexui.AddInboundRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			id := nextID
			nextID++
			inb := threexui.Inbound{
				ID:             id,
				Remark:         req.Remark,
				Enable:         req.Enable,
				Port:           req.Port,
				Protocol:       req.Protocol,
				Settings:       req.Settings,
				StreamSettings: req.StreamSettings,
				Sniffing:       req.Sniffing,
			}
			inbounds[id] = inb
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": inb})
		case "/panel/api/inbounds/get/10":
			inb, ok := inbounds[10]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": inb})
		case "/panel/api/inbounds/update/10":
			var req threexui.AddInboundRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			inb := inbounds[10]
			inb.Remark = req.Remark
			inb.Enable = req.Enable
			inb.Port = req.Port
			inbounds[10] = inb
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": inb})
		case "/panel/api/inbounds/del/10":
			delete(inbounds, 10)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock3x.Close()

	certSum := sha256.Sum256(mock3x.Certificate().Raw)
	certPin := hex.EncodeToString(certSum[:])

	srv, store, handler, superPath, _ := setupPhase2Server(t)
	srv.SetAllowLoopbackForTest(true)
	superCookies, superCSRF := loginSession(t, handler, superPath, "super", "SuperPass123!")

	panelRec := doAuthedJSON(handler, http.MethodPost, superPath+"/api/node-panels", superCookies, superCSRF, map[string]any{
		"name":             "3x-UI DE",
		"panel_type":       models.PanelType3xUI,
		"base_url":         mock3x.URL,
		"auth_mode":        models.PanelAuthBearer,
		"token":            "xui-secret-token",
		"tls_mode":         models.TLSModePin,
		"pinned_sha256":    certPin,
		"permission_level": models.PermClientManagement,
		"api_generation":   models.APIGenV3Modern,
	})
	if panelRec.Code != http.StatusCreated {
		t.Fatalf("create 3x-ui panel: %d %s", panelRec.Code, panelRec.Body.String())
	}
	var panelResp struct {
		Panel models.NodePanel `json:"panel"`
	}
	_ = json.Unmarshal(panelRec.Body.Bytes(), &panelResp)
	panelID := panelResp.Panel.ID

	badProtoRec := doAuthedJSON(handler, http.MethodPost, fmt.Sprintf("%s/api/node-panels/%d/inbounds", superPath, panelID), superCookies, superCSRF, map[string]any{
		"tag":         "wg-unsupported",
		"protocol":    "wireguard",
		"listen_port": 51820,
	})
	if badProtoRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported wireguard protocol on 3x-UI, got %d %s", badProtoRec.Code, badProtoRec.Body.String())
	}

	createRec := doAuthedJSON(handler, http.MethodPost, fmt.Sprintf("%s/api/node-panels/%d/inbounds", superPath, panelID), superCookies, superCSRF, map[string]any{
		"tag":         "xui-vless-443",
		"remark":      "DE 3x-UI VLESS",
		"protocol":    "vless",
		"listen_port": 443,
		"settings":    map[string]any{"network": "raw", "security": "none"},
		"enabled":     true,
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create 3x-ui inbound: %d %s", createRec.Code, createRec.Body.String())
	}

	refreshed, _ := store.GetNodePanelByID(context.Background(), panelID)
	if refreshed.InboundCount != 1 {
		t.Fatalf("expected panel inbound_count refreshed to 1, got %d", refreshed.InboundCount)
	}

	updateRec := doAuthedJSON(handler, http.MethodPatch, fmt.Sprintf("%s/api/node-panels/%d/inbounds/10", superPath, panelID), superCookies, superCSRF, map[string]any{
		"remark":      "DE 3x-UI Updated",
		"listen_port": 8443,
	})
	if updateRec.Code != http.StatusOK || !strings.Contains(updateRec.Body.String(), "DE 3x-UI Updated") {
		t.Fatalf("update 3x-ui inbound: %d %s", updateRec.Code, updateRec.Body.String())
	}

	toggleRec := doAuthedJSON(handler, http.MethodPost, fmt.Sprintf("%s/api/node-panels/%d/inbounds/10/toggle", superPath, panelID), superCookies, superCSRF, nil)
	if toggleRec.Code != http.StatusOK || !strings.Contains(toggleRec.Body.String(), `"enabled":false`) {
		t.Fatalf("toggle 3x-ui inbound: %d %s", toggleRec.Code, toggleRec.Body.String())
	}

	passHash, _ := crypto.HashPassword("ResPass123!")
	_, _ = store.CreateAdmin(context.Background(), &models.Admin{
		Username:     "res_xui_denied",
		PasswordHash: passHash,
		Role:         models.RoleReseller,
		CustomPath:   "/res-xui-denied",
		Enabled:      true,
		Permissions: models.AdminPermissions{
			CanManageInbounds: true,
			AllowedNodes:      []int64{99999},
		},
	})
	deniedCookies, deniedCSRF := loginSession(t, handler, "/res-xui-denied", "res_xui_denied", "ResPass123!")
	forbidRec := doAuthedJSON(handler, http.MethodDelete, fmt.Sprintf("/res-xui-denied/api/node-panels/%d/inbounds/10", panelID), deniedCookies, deniedCSRF, nil)
	if forbidRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for out-of-scope reseller on 3x-ui delete, got %d", forbidRec.Code)
	}

	delRec := doAuthedJSON(handler, http.MethodDelete, fmt.Sprintf("%s/api/node-panels/%d/inbounds/10", superPath, panelID), superCookies, superCSRF, nil)
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete 3x-ui inbound: %d %s", delRec.Code, delRec.Body.String())
	}
	refreshedAfterDel, _ := store.GetNodePanelByID(context.Background(), panelID)
	if refreshedAfterDel.InboundCount != 0 {
		t.Fatalf("expected panel inbound_count refreshed to 0 after delete, got %d", refreshedAfterDel.InboundCount)
	}
}
