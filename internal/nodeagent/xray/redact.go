package xray

import (
	"encoding/json"
	"strings"
)

const RedactedPlaceholder = "[REDACTED]"

func RedactConfigJSON(raw []byte) ([]byte, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return []byte("{}"), nil
	}
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, err
	}
	sanitized := redactValueRecursive(root)
	return json.MarshalIndent(sanitized, "", "  ")
}

func redactValueRecursive(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, val := range typed {
			if isSensitiveConfigKey(k) {
				out[k] = maskSensitiveValue(val)
			} else {
				out[k] = redactValueRecursive(val)
			}
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, elem := range typed {
			out[i] = redactValueRecursive(elem)
		}
		return out
	default:
		return v
	}
}

func isSensitiveConfigKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "privatekey", "private_key",
		"secretkey", "secret_key",
		"presharedkey", "preshared_key", "psk",
		"password", "pass",
		"secret", "bare_secret",
		"key", "keyinline", "key_inline",
		"seed", "tls_crypt_key":
		return true
	default:
		return false
	}
}

func maskSensitiveValue(val any) any {
	switch typed := val.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return ""
		}
		return RedactedPlaceholder
	case []any:
		if len(typed) == 0 {
			return typed
		}
		return []string{RedactedPlaceholder}
	case []string:
		if len(typed) == 0 {
			return typed
		}
		return []string{RedactedPlaceholder}
	default:
		if val == nil {
			return nil
		}
		return RedactedPlaceholder
	}
}
