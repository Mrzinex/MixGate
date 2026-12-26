package mtproto

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"mixgate/internal/agenthub"
)

func TestMTProtoFakeTLSFrontingHandshakeAndCounters(t *testing.T) {
	frontingSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fronting-ok"))
	}))
	defer frontingSrv.Close()

	frontHost, frontPortStr, err := net.SplitHostPort(frontingSrv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split fronting addr: %v", err)
	}
	frontPort, err := strconv.Atoi(frontPortStr)
	if err != nil {
		t.Fatalf("parse fronting port: %v", err)
	}

	probeLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("allocate free port: %v", err)
	}
	mtPort := probeLn.Addr().(*net.TCPAddr).Port
	_ = probeLn.Close()

	secret, err := GenerateFakeTLSSecret("fronting.example.com")
	if err != nil {
		t.Fatalf("generate faketls secret: %v", err)
	}

	rawSettings, err := json.Marshal(InboundSettings{
		Secret:             secret,
		FakeTLSDomain:      "fronting.example.com",
		ListenIP:           "127.0.0.1",
		PreferIP:           "prefer-ipv4",
		DomainFrontingHost: frontHost,
		DomainFrontingPort: uint(frontPort),
	})
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}

	mgr := NewManager()
	defer func() { _ = mgr.Reconcile(nil) }()

	if err := mgr.Reconcile([]agenthub.SyncInbound{
		{
			InboundID:  101,
			Tag:        "mtproto-test",
			Protocol:   "mtproto",
			Engine:     "mtproto",
			ListenPort: mtPort,
			Enabled:    true,
			Settings:   rawSettings,
		},
	}); err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(mtPort))
	var tlsConn *tls.Conn
	var dialErr error
	for attempt := 0; attempt < 20; attempt++ {
		tlsConn, dialErr = tls.DialWithDialer(
			&net.Dialer{Timeout: 3 * time.Second},
			"tcp",
			addr,
			&tls.Config{
				ServerName:         "fronting.example.com",
				InsecureSkipVerify: true,
			},
		)
		if dialErr == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if dialErr != nil {
		t.Fatalf("FakeTLS fronting handshake failed (expected real ServerHello, not 0-byte EOF): %v (lastErr=%q)", dialErr, mgr.LastError())
	}
	defer tlsConn.Close()

	state := tlsConn.ConnectionState()
	if !state.HandshakeComplete || len(state.PeerCertificates) == 0 {
		t.Fatalf("expected completed TLS handshake with fronting server certificate, got state=%+v", state)
	}

	_ = tlsConn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(tlsConn, "GET / HTTP/1.1\r\nHost: fronting.example.com\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatalf("write HTTP over fronted TLS: %v", err)
	}
	respBytes, err := io.ReadAll(tlsConn)
	if err != nil {
		t.Fatalf("read HTTP over fronted TLS: %v", err)
	}
	if !strings.Contains(string(respBytes), "fronting-ok") {
		t.Fatalf("expected fronting HTTP response body, got %q", string(respBytes))
	}

	rx, tx := mgr.Counters()
	if rx <= 0 || tx <= 0 {
		t.Fatalf("expected non-zero Rx/Tx counters from countingConn, got rx=%d tx=%d", rx, tx)
	}
}
