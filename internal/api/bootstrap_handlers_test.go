package api

import (
	"strings"
	"testing"
)

func TestAgentBootstrapVerifiesBinaryAndMenuChecksums(t *testing.T) {
	script := renderAgentBootstrapScript("node_mix", "https://master.example", "enroll-token", "v1.2.3")

	for _, expected := range []string{
		`awk -v name="${ASSET_NAME}"`,
		`awk -v name="${MENU_SCRIPT}"`,
		`"${ASSET_SHA}" "${TMP_DIR}/${ASSET_NAME}" | sha256sum -c -`,
		`"${MENU_SHA}" "${TMP_DIR}/${MENU_SCRIPT}" | sha256sum -c -`,
		`Downloaded management script has an invalid header.`,
	} {
		if !strings.Contains(script, expected) {
			t.Errorf("bootstrap script missing %q", expected)
		}
	}
	if strings.Contains(script, `ln -sf "${INSTALL_DIR}/${BIN_NAME}-bin" "${INSTALL_DIR}/${BIN_NAME}"`) {
		t.Fatal("bootstrap must not fall back to an unverified management script")
	}
	if strings.Contains(script, "--insecure") {
		t.Fatal("bootstrap must not enable an insecure enrollment fallback")
	}
}
