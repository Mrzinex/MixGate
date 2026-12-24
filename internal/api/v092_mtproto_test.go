package api

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"mixgate/internal/nodeagent/mtproto"
)

func TestNormalizeMTProtoSettingsAutoGenAndValidation(t *testing.T) {
	outAuto, err := normalizeAndValidateInboundSettings("mtproto", nil)
	if err != nil {
		t.Fatalf("empty mtproto settings should auto-generate secret: %v", err)
	}
	var autoSettings mtproto.InboundSettings
	if err := json.Unmarshal([]byte(outAuto), &autoSettings); err != nil {
		t.Fatalf("unmarshal auto settings: %v", err)
	}
	if err := mtproto.ValidateFakeTLSSecret(autoSettings.Secret); err != nil {
		t.Fatalf("auto-generated secret invalid: %q err=%v", autoSettings.Secret, err)
	}
	if len(autoSettings.BareSecret) != 32 {
		t.Fatalf("expected 32-hex bare secret, got %q", autoSettings.BareSecret)
	}

	bare := "0123456789abcdef0123456789abcdef"
	validInputs := []struct {
		name   string
		secret string
		want   string
	}{
		{"standard", bare, bare},
		{"dd", "dd" + bare, "dd" + bare},
		{"ee", "ee" + bare + hex.EncodeToString([]byte("bing.com")), "ee" + bare + hex.EncodeToString([]byte("bing.com"))},
	}
	for _, tc := range validInputs {
		raw := json.RawMessage(`{"secret":"` + tc.secret + `"}`)
		out, err := normalizeAndValidateInboundSettings("mtproto", raw)
		if err != nil {
			t.Fatalf("valid %s secret rejected: %v", tc.name, err)
		}
		var parsed mtproto.InboundSettings
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Fatalf("unmarshal %s: %v", tc.name, err)
		}
		if parsed.Secret != tc.want || parsed.BareSecret != bare {
			t.Fatalf("%s mismatch: secret=%q bare=%q", tc.name, parsed.Secret, parsed.BareSecret)
		}
		if tc.name == "ee" && parsed.FakeTLSDomain != "bing.com" {
			t.Fatalf("expected FakeTLSDomain bing.com extracted from ee secret, got %q", parsed.FakeTLSDomain)
		}
	}

	badInputs := []string{
		`{"secret":"broken-secret"}`,
		`{"secret":"ee1234"}`,
		`{"secret":"ee` + bare + `000102"}`,
		`{"bare_secret":"not-32-hex"}`,
	}
	for _, bad := range badInputs {
		if _, err := normalizeAndValidateInboundSettings("mtproto", json.RawMessage(bad)); err == nil {
			t.Fatalf("expected malformed mtproto settings %s to be rejected", bad)
		} else if !strings.Contains(strings.ToLower(err.Error()), "secret") {
			t.Fatalf("expected clear secret validation error for %s, got %v", bad, err)
		}
	}
}
