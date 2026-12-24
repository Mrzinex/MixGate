package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"mixgate/internal/agenthub"
	"mixgate/internal/models"
	"mixgate/internal/pki"
)

func TestV092TelemetryWindowsAndHardwareMetrics(t *testing.T) {
	srv, store, handler, superPath, _ := setupPhase2Server(t)
	ctx := context.Background()
	ca, err := pki.EnsureCA(ctx, store, "", "127.0.0.1")
	if err != nil {
		t.Fatalf("ensure CA: %v", err)
	}
	hub := agenthub.NewHub(store, ca)
	srv.SetControlPlane(ca, hub)

	nodeID, err := store.CreateNode(ctx, &models.Node{
		NodeUUID: "v092-hw-node",
		Name:     "de-hw-01",
		Host:     "198.51.100.92",
		Status:   "online",
		NodeRole: models.NodeRoleMix,
	})
	if err != nil {
		t.Fatalf("create node: %v", err)
	}

	now := time.Now().UTC()
	for i := 1; i <= 6; i++ {
		ts := now.Add(-time.Duration(i*3) * time.Hour)
		_ = store.InsertTelemetrySnapshot(ctx, ts.Unix(), models.TrafficPoint{
			Timestamp:      ts.Format(time.RFC3339),
			CPUUsage:       25 + float64(i),
			RAMUsage:       45 + float64(i),
			SwapUsage:      12.5,
			DiskUsage:      33.2,
			RxBytes:        int64(i * 10240),
			TxBytes:        int64(i * 20480),
			OnlineClients:  i,
			TCPConnections: 10 + i,
			UDPConnections: 4 + i,
		})
	}

	hub.ProcessHeartbeat(ctx, nodeID, agenthub.HeartbeatPayload{
		AgentVersion:   "v0.9.2",
		CPUUsage:       42.5,
		CPUCores:       4,
		CPUThreads:     8,
		CPUGHz:         3.45,
		RAMUsage:       55.0,
		RAMUsedBytes:   4400 * 1024 * 1024,
		RAMTotalBytes:  8000 * 1024 * 1024,
		SwapUsedBytes:  512 * 1024 * 1024,
		SwapTotalBytes: 2048 * 1024 * 1024,
		SwapUsage:      25.0,
		DiskUsage:      40.0,
		DiskUsedBytes:  40 * 1024 * 1024 * 1024,
		DiskTotalBytes: 100 * 1024 * 1024 * 1024,
		DiskFreeBytes:  60 * 1024 * 1024 * 1024,
		NetRxRate:      150000,
		NetTxRate:      300000,
		TCPConnections: 64,
		UDPConnections: 18,
		OSUptimeSec:    864000,
		XrayUptimeSec:  43200,
		EngineStatus: models.NodeEngineStatus{
			XrayRunning:   true,
			XrayVersion:   "26.2.6",
			XrayUptimeSec: 43200,
			OSUptimeSec:   864000,
		},
	})

	cookies, csrf := loginSession(t, handler, superPath, "super", "SuperPass123!")

	for _, win := range []string{"2m", "10m", "30m", "1h", "24h"} {
		rec := doAuthedJSON(handler, http.MethodGet, superPath+"/api/dashboard/info?window="+win, cookies, csrf, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("dashboard info window=%s failed (%d): %s", win, rec.Code, rec.Body.String())
		}
		var info models.DashboardInfo
		if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
			t.Fatalf("unmarshal dashboard info: %v", err)
		}
		if info.Window != win {
			t.Fatalf("expected window=%s, got %q", win, info.Window)
		}
		if info.PanelRAMBytes <= 0 || info.PanelGoroutines <= 0 {
			t.Fatalf("expected positive panel runtime stats, got ram=%d goroutines=%d", info.PanelRAMBytes, info.PanelGoroutines)
		}
		if len(info.Nodes) != 1 {
			t.Fatalf("expected 1 node, got %d", len(info.Nodes))
		}
		n := info.Nodes[0]
		if n.CPUCores != 4 || n.CPUThreads != 8 || n.CPUGHz < 3.4 {
			t.Fatalf("unexpected CPU hardware telemetry: %+v", n)
		}
		if n.RAMUsedBytes != 4400*1024*1024 || n.RAMTotalBytes != 8000*1024*1024 {
			t.Fatalf("unexpected RAM hardware telemetry: used=%d total=%d", n.RAMUsedBytes, n.RAMTotalBytes)
		}
		if n.SwapUsedBytes != 512*1024*1024 || n.SwapTotalBytes != 2048*1024*1024 || n.SwapPercent != 25.0 {
			t.Fatalf("unexpected swap telemetry: used=%d total=%d pct=%.2f", n.SwapUsedBytes, n.SwapTotalBytes, n.SwapPercent)
		}
		if n.DiskFreeBytes != 60*1024*1024*1024 || n.OSUptimeSec != 864000 || n.XrayUptimeSec != 43200 {
			t.Fatalf("unexpected disk/uptime telemetry: free=%d os=%d xray=%d", n.DiskFreeBytes, n.OSUptimeSec, n.XrayUptimeSec)
		}
		if len(info.LiveMetrics) == 0 {
			t.Fatalf("expected non-empty live_metrics for window=%s", win)
		}
		if win == "24h" && len(info.LiveMetrics) < 3 {
			t.Fatalf("expected historical points in 24h window, got %d", len(info.LiveMetrics))
		}
	}
}

func TestV092NodeXrayConfigRedactionAndMetrics(t *testing.T) {
	srv, store, handler, superPath, _ := setupPhase2Server(t)
	ctx := context.Background()
	ca, err := pki.EnsureCA(ctx, store, "", "127.0.0.1")
	if err != nil {
		t.Fatalf("ensure CA: %v", err)
	}
	hub := agenthub.NewHub(store, ca)
	srv.SetControlPlane(ca, hub)

	nodeID, err := store.CreateNode(ctx, &models.Node{
		NodeUUID: "v092-xray-cfg-node",
		Name:     "nl-xray-01",
		Host:     "198.51.100.93",
		Status:   "online",
		NodeRole: models.NodeRoleMix,
	})
	if err != nil {
		t.Fatalf("create node: %v", err)
	}

	cookies, csrf := loginSession(t, handler, superPath, "super", "SuperPass123!")

	secretPrivKey := "SUPER_SECRET_REALITY_PRIV_KEY_999"
	secretSSPass := "SUPER_SECRET_SS_PASSWORD_888"

	rec1 := doAuthedJSON(handler, http.MethodPost, superPath+"/api/inbounds", cookies, csrf, map[string]any{
		"node_id":     nodeID,
		"tag":         "vless-reality-nl",
		"remark":      "NL Reality",
		"protocol":    "vless",
		"listen_port": 443,
		"settings": map[string]any{
			"decryption": "none",
			"stream": map[string]any{
				"network":  "raw",
				"security": "reality",
				"reality": map[string]any{
					"dest":         "www.microsoft.com:443",
					"server_names": []string{"www.microsoft.com"},
					"private_key":  secretPrivKey,
					"public_key":   "PUBKEY_VISIBLE_123",
					"short_ids":    []string{"abcd1234"},
				},
			},
		},
		"enabled": true,
	})
	if rec1.Code != http.StatusCreated {
		t.Fatalf("create vless inbound failed (%d): %s", rec1.Code, rec1.Body.String())
	}

	rec2 := doAuthedJSON(handler, http.MethodPost, superPath+"/api/inbounds", cookies, csrf, map[string]any{
		"node_id":     nodeID,
		"tag":         "ss-nl",
		"remark":      "NL SS",
		"protocol":    "shadowsocks",
		"listen_port": 8388,
		"settings": map[string]any{
			"method":   "chacha20-ietf-poly1305",
			"password": secretSSPass,
		},
		"enabled": true,
	})
	if rec2.Code != http.StatusCreated {
		t.Fatalf("create ss inbound failed (%d): %s", rec2.Code, rec2.Body.String())
	}

	cfgRec := doAuthedJSON(handler, http.MethodGet, fmt.Sprintf("%s/api/nodes/%d/xray-config", superPath, nodeID), cookies, csrf, nil)
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("xray-config failed (%d): %s", cfgRec.Code, cfgRec.Body.String())
	}
	var cfgResp struct {
		NodeID     int64  `json:"node_id"`
		Redacted   bool   `json:"redacted"`
		Source     string `json:"source"`
		ConfigJSON string `json:"config_json"`
	}
	if err := json.Unmarshal(cfgRec.Body.Bytes(), &cfgResp); err != nil {
		t.Fatalf("unmarshal xray-config: %v", err)
	}
	if !cfgResp.Redacted {
		t.Fatalf("expected redacted=true")
	}
	if strings.Contains(cfgResp.ConfigJSON, secretPrivKey) {
		t.Fatalf("reality privateKey leaked in xray-config")
	}
	if strings.Contains(cfgResp.ConfigJSON, secretSSPass) {
		t.Fatalf("shadowsocks password leaked in xray-config")
	}
	if !strings.Contains(cfgResp.ConfigJSON, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] marker in config_json")
	}
	if !strings.Contains(cfgResp.ConfigJSON, "vless-reality-nl") || !strings.Contains(cfgResp.ConfigJSON, "ss-nl") {
		t.Fatalf("expected inbound tags to remain visible in config_json")
	}

	metricsRec := doAuthedJSON(handler, http.MethodGet, fmt.Sprintf("%s/api/nodes/%d/xray-metrics", superPath, nodeID), cookies, csrf, nil)
	if metricsRec.Code != http.StatusOK {
		t.Fatalf("xray-metrics failed (%d): %s", metricsRec.Code, metricsRec.Body.String())
	}
	var metricsResp models.XrayMetricsSnapshot
	if err := json.Unmarshal(metricsRec.Body.Bytes(), &metricsResp); err != nil {
		t.Fatalf("unmarshal xray-metrics: %v", err)
	}
	if metricsResp.NodeID != nodeID || len(metricsResp.Inbounds) < 2 || len(metricsResp.Outbounds) < 2 {
		t.Fatalf("unexpected xray-metrics snapshot: %+v", metricsResp)
	}
}

func TestV092InboundSubOrderStatsCloneBulkExport(t *testing.T) {
	srv, store, handler, superPath, _ := setupPhase2Server(t)
	ctx := context.Background()
	ca, err := pki.EnsureCA(ctx, store, "", "127.0.0.1")
	if err != nil {
		t.Fatalf("ensure CA: %v", err)
	}
	hub := agenthub.NewHub(store, ca)
	srv.SetControlPlane(ca, hub)

	nodeID, err := store.CreateNode(ctx, &models.Node{
		NodeUUID: "v092-inb-node",
		Name:     "fi-inb-01",
		Host:     "198.51.100.94",
		Status:   "online",
		NodeRole: models.NodeRoleMix,
	})
	if err != nil {
		t.Fatalf("create node: %v", err)
	}

	cookies, csrf := loginSession(t, handler, superPath, "super", "SuperPass123!")

	createInb := func(tag, remark string, port, subOrder int) models.Inbound {
		rec := doAuthedJSON(handler, http.MethodPost, superPath+"/api/inbounds", cookies, csrf, map[string]any{
			"node_id":     nodeID,
			"tag":         tag,
			"remark":      remark,
			"protocol":    "vless",
			"listen_port": port,
			"sub_order":   subOrder,
			"settings":    map[string]any{"stream": map[string]any{"network": "raw", "security": "reality"}},
			"enabled":     true,
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create inbound %s failed (%d): %s", tag, rec.Code, rec.Body.String())
		}
		var resp struct {
			Inbound models.Inbound `json:"inbound"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp.Inbound
	}

	inbSecond := createInb("vless-second", "SECOND_TAG", 20443, 20)
	inbFirst := createInb("vless-first", "FIRST_TAG", 20444, 5)

	if inbFirst.SubOrder != 5 || inbSecond.SubOrder != 20 {
		t.Fatalf("unexpected sub_order values: first=%d second=%d", inbFirst.SubOrder, inbSecond.SubOrder)
	}

	createClient := func(name string, limitBytes int64, expiry *time.Time, enabled bool) models.Client {
		payload := map[string]any{
			"inbound_ids":         []int64{inbSecond.ID, inbFirst.ID},
			"email_or_name":       name,
			"traffic_limit_bytes": limitBytes,
			"max_devices":         5,
			"enabled":             enabled,
		}
		if expiry != nil {
			payload["expiry_time"] = expiry.UTC().Format(time.RFC3339)
		}
		rec := doAuthedJSON(handler, http.MethodPost, superPath+"/api/clients", cookies, csrf, payload)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create client %s failed (%d): %s", name, rec.Code, rec.Body.String())
		}
		var resp struct {
			Client models.Client `json:"client"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp.Client
	}

	activeCl := createClient("user-active", 10*1024*1024*1024, nil, true)
	depletedCl := createClient("user-depleted", 1000, nil, true)
	past := time.Now().UTC().Add(-24 * time.Hour)
	_ = createClient("user-expired", 0, &past, true)
	_ = createClient("user-disabled", 0, nil, false)

	hub.ProcessHeartbeat(ctx, nodeID, agenthub.HeartbeatPayload{
		AgentVersion: "v0.9.2",
		PeerStats: []agenthub.PeerTrafficStat{
			{
				ClientID:   depletedCl.ID,
				InboundID:  inbFirst.ID,
				Identifier: depletedCl.EmailOrName,
				RxBytes:    600,
				TxBytes:    600,
				IsDelta:    true,
			},
		},
		InboundStats: []agenthub.InboundTrafficStat{
			{InboundID: inbFirst.ID, Tag: inbFirst.Tag, RxRate: 12345, TxRate: 67890},
		},
	})

	listRec := doAuthedJSON(handler, http.MethodGet, superPath+"/api/inbounds", cookies, csrf, nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list inbounds failed (%d): %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Inbounds []models.Inbound `json:"inbounds"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &listResp)
	if len(listResp.Inbounds) != 2 {
		t.Fatalf("expected 2 inbounds, got %d", len(listResp.Inbounds))
	}
	if listResp.Inbounds[0].ID != inbFirst.ID || listResp.Inbounds[1].ID != inbSecond.ID {
		t.Fatalf("expected inbounds ordered by sub_order ASC (5 then 20), got %d then %d", listResp.Inbounds[0].SubOrder, listResp.Inbounds[1].SubOrder)
	}
	if listResp.Inbounds[0].RxRate != 12345 || listResp.Inbounds[0].TxRate != 67890 {
		t.Fatalf("expected live rates rx=12345 tx=67890, got rx=%d tx=%d", listResp.Inbounds[0].RxRate, listResp.Inbounds[0].TxRate)
	}
	st := listResp.Inbounds[0].ClientStats
	if st.Total != 4 || st.Active != 1 || st.Depleted != 1 || st.Expired != 1 || st.Disabled != 1 {
		t.Fatalf("unexpected inbound client_stats: %+v", st)
	}

	exportClientRec := doAuthedJSON(handler, http.MethodGet, fmt.Sprintf("%s/api/clients/%d/export", superPath, activeCl.ID), cookies, csrf, nil)
	if exportClientRec.Code != http.StatusOK {
		t.Fatalf("client export failed (%d): %s", exportClientRec.Code, exportClientRec.Body.String())
	}
	var clientExp struct {
		Configs []struct {
			InboundID int64  `json:"inbound_id"`
			ShareURI  string `json:"share_uri"`
		} `json:"configs"`
	}
	if err := json.Unmarshal(exportClientRec.Body.Bytes(), &clientExp); err != nil {
		t.Fatalf("unmarshal client export: %v", err)
	}
	if len(clientExp.Configs) < 2 || clientExp.Configs[0].InboundID != inbFirst.ID || clientExp.Configs[1].InboundID != inbSecond.ID {
		t.Fatalf("expected client export ordered by sub_order ASC (first=%d before second=%d), got %+v", inbFirst.ID, inbSecond.ID, clientExp.Configs)
	}

	if !strings.Contains(clientExp.Configs[0].ShareURI, "FIRST_TAG") || !strings.Contains(clientExp.Configs[1].ShareURI, "SECOND_TAG") {
		t.Fatalf("expected share URIs ordered by sub_order ASC (FIRST_TAG before SECOND_TAG), got %+v", clientExp.Configs)
	}

	cloneRec := doAuthedJSON(handler, http.MethodPost, fmt.Sprintf("%s/api/inbounds/%d/clone", superPath, inbFirst.ID), cookies, csrf, nil)
	if cloneRec.Code != http.StatusCreated {
		t.Fatalf("clone inbound failed (%d): %s", cloneRec.Code, cloneRec.Body.String())
	}
	var cloneResp struct {
		Inbound models.Inbound `json:"inbound"`
	}
	_ = json.Unmarshal(cloneRec.Body.Bytes(), &cloneResp)
	if cloneResp.Inbound.ID == inbFirst.ID || cloneResp.Inbound.ListenPort == inbFirst.ListenPort || cloneResp.Inbound.SubOrder != inbFirst.SubOrder+1 {
		t.Fatalf("unexpected cloned inbound: %+v", cloneResp.Inbound)
	}

	bulkRec := doAuthedJSON(handler, http.MethodPost, superPath+"/api/inbounds/bulk", cookies, csrf, map[string]any{
		"action":      "disable",
		"inbound_ids": []int64{cloneResp.Inbound.ID},
	})
	if bulkRec.Code != http.StatusOK {
		t.Fatalf("bulk disable failed (%d): %s", bulkRec.Code, bulkRec.Body.String())
	}
	reloadedClone, err := store.GetInboundByID(ctx, cloneResp.Inbound.ID)
	if err != nil || reloadedClone.Enabled {
		t.Fatalf("expected cloned inbound disabled after bulk action, err=%v enabled=%v", err, reloadedClone.Enabled)
	}

	exportRec := doAuthedJSON(handler, http.MethodPost, superPath+"/api/inbounds/export-links", cookies, csrf, map[string]any{
		"inbound_ids": []int64{inbFirst.ID, inbSecond.ID},
	})
	if exportRec.Code != http.StatusOK {
		t.Fatalf("export-links failed (%d): %s", exportRec.Code, exportRec.Body.String())
	}
	var exportResp struct {
		Links []string `json:"links"`
		Count int      `json:"count"`
	}
	_ = json.Unmarshal(exportRec.Body.Bytes(), &exportResp)
	if exportResp.Count < 2 || len(exportResp.Links) < 2 {
		t.Fatalf("expected exported links >= 2, got %+v", exportResp)
	}
}
