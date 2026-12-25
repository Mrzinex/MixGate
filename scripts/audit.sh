#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

FAILURES=0

check_zero_comments() {
  local violations=0
  local f

  while IFS= read -r -d '' f; do
    if grep -nE '^[[:space:]]*(//|/\*|\*/)' "${f}" | grep -vE '^[0-9]+:[[:space:]]*//go:(embed|build)' >/dev/null 2>&1; then
      echo "COMMENT VIOLATION (Go): ${f}"
      grep -nE '^[[:space:]]*(//|/\*|\*/)' "${f}" | grep -vE '^[0-9]+:[[:space:]]*//go:(embed|build)' | head -n 5
      violations=$((violations + 1))
    fi
  done < <(find cmd internal web -maxdepth 5 -type f -name '*.go' -print0 2>/dev/null)

  while IFS= read -r -d '' f; do
    if grep -nE '^[[:space:]]*(//|/\*|\*/|<!--)' "${f}" >/dev/null 2>&1; then
      echo "COMMENT VIOLATION (TS/CSS): ${f}"
      grep -nE '^[[:space:]]*(//|/\*|\*/|<!--)' "${f}" | head -n 5
      violations=$((violations + 1))
    fi
  done < <(find web/src -type f \( -name '*.ts' -o -name '*.tsx' -o -name '*.css' \) -print0 2>/dev/null)

  while IFS= read -r -d '' f; do
    if grep -nE '^[[:space:]]*(--|/\*)' "${f}" >/dev/null 2>&1; then
      echo "COMMENT VIOLATION (SQL): ${f}"
      grep -nE '^[[:space:]]*(--|/\*)' "${f}" | head -n 5
      violations=$((violations + 1))
    fi
  done < <(find internal -type f -name '*.sql' -print0 2>/dev/null)

  while IFS= read -r -d '' f; do
    if awk 'NR>1 && /^[[:space:]]*#/ { print NR ":" $0; found=1 } END { exit !found }' "${f}" >/dev/null 2>&1; then
      echo "COMMENT VIOLATION (SH): ${f}"
      awk 'NR>1 && /^[[:space:]]*#/ { print NR ":" $0 }' "${f}" | head -n 5
      violations=$((violations + 1))
    fi
  done < <(find scripts -type f -name '*.sh' -print0 2>/dev/null)

  if [[ "${violations}" -gt 0 ]]; then
    echo "FAILED: Found ${violations} file(s) with comment violations."
    FAILURES=$((FAILURES + 1))
  else
    echo "PASS: Zero-Comments policy verified across .go, .ts, .tsx, .css, .sql, .sh."
  fi
}

check_zero_native_select() {
  local hits
  hits="$(grep -rnE '<select([[:space:]>]|$)' web/src/ 2>/dev/null || true)"
  if [[ -n "${hits}" ]]; then
    echo "FAILED: Native <select> tags detected in web/src/:"
    echo "${hits}"
    FAILURES=$((FAILURES + 1))
  else
    echo "PASS: Zero native <select> tags in web/src/."
  fi
}

check_zero_native_date_input() {
  local hits
  hits="$(grep -rnE 'type=["'\''](date|datetime-local|time|checkbox|radio|range|color)["'\'']' web/src/ 2>/dev/null || true)"
  if [[ -n "${hits}" ]]; then
    echo "FAILED: Native browser input control detected in web/src/:"
    echo "${hits}"
    FAILURES=$((FAILURES + 1))
  else
    echo "PASS: Zero native checkbox/radio/range/color/date/time controls in web/src/."
  fi
}

check_zero_native_file_input() {
  local hits
  hits="$(grep -rnE 'type=["'\'']file["'\'']' web/src/ --exclude='FileDropButton.tsx' 2>/dev/null || true)"
  if [[ -n "${hits}" ]]; then
    echo "FAILED: Raw native <input type=\"file\"> detected outside FileDropButton.tsx:"
    echo "${hits}"
    FAILURES=$((FAILURES + 1))
  else
    echo "PASS: Zero raw native <input type=\"file\"> controls outside FileDropButton.tsx."
  fi
}

check_zero_native_dialogs() {
  local hits
  hits="$(grep -rnE 'window\.(alert|confirm|prompt)[[:space:]]*\(' web/src/ 2>/dev/null || true)"
  if [[ -n "${hits}" ]]; then
    echo "FAILED: Native browser dialog (window.alert/confirm/prompt) detected in web/src/:"
    echo "${hits}"
    FAILURES=$((FAILURES + 1))
  else
    echo "PASS: Zero native window.alert/confirm/prompt calls in web/src/."
  fi
}

check_bash_syntax() {
  local f err=0
  while IFS= read -r -d '' f; do
    if ! bash -n "${f}"; then
      echo "FAILED: bash -n syntax error in ${f}"
      err=$((err + 1))
    fi
  done < <(find scripts -type f -name '*.sh' -print0 2>/dev/null)

  if [[ "${err}" -gt 0 ]]; then
    FAILURES=$((FAILURES + 1))
  else
    echo "PASS: All shell scripts passed bash -n syntax validation."
  fi
}

check_bot_python310_compat() {
  local py_bin=""
  if command -v python3 >/dev/null 2>&1 && python3 -c "import sys" >/dev/null 2>&1; then
    py_bin="python3"
  elif command -v python >/dev/null 2>&1 && python -c "import sys" >/dev/null 2>&1; then
    py_bin="python"
  fi
  if [[ -z "${py_bin}" ]]; then
    echo "FAILED: python3/python not found to verify bot/ Python 3.10 compatibility."
    FAILURES=$((FAILURES + 1))
    return
  fi
  if "${py_bin}" - <<'PYEOF'
import ast
import pathlib
import sys

root = pathlib.Path("bot")
errors = []

def safe_segment(src, lines, node):
    start = max(0, getattr(node, "lineno", 1) - 1)
    end = getattr(node, "end_lineno", start + 1)
    raw_span = "\n".join(lines[start:end])
    if "\\" not in raw_span:
        return ""
    try:
        return ast.get_source_segment(src, node) or ""
    except Exception:
        return raw_span

for p in sorted(root.rglob("*.py")):
    src = p.read_text(encoding="utf-8")
    try:
        tree = ast.parse(src, filename=str(p), feature_version=(3, 10))
    except SyntaxError as e:
        errors.append(f"{p}:{e.lineno}: {e.msg}")
        continue
    lines = src.splitlines()
    for node in ast.walk(tree):
        if isinstance(node, ast.JoinedStr):
            for val in node.values:
                if isinstance(val, ast.FormattedValue):
                    seg = safe_segment(src, lines, val.value)
                    if "\\" in seg:
                        errors.append(f"{p}:{val.lineno}: backslash inside f-string expression")

if errors:
    for err in errors:
        print(f"PYTHON 3.10 VIOLATION: {err}")
    sys.exit(1)
PYEOF
  then
    echo "PASS: All bundled bot/*.py files passed Python 3.10 AST & f-string validation."
  else
    echo "FAILED: Bundled bot/*.py files failed Python 3.10 compatibility check."
    FAILURES=$((FAILURES + 1))
  fi
}

check_zero_comments
check_zero_native_select
check_zero_native_date_input
check_zero_native_file_input
check_zero_native_dialogs
check_bash_syntax
check_bot_python310_compat

if [[ "${FAILURES}" -gt 0 ]]; then
  echo "AUDIT FAILED (${FAILURES} check group(s) failed)."
  exit 1
fi

echo "ALL AUDIT CHECKS PASSED."
