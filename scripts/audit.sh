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

module_files = {}
for p in sorted(root.rglob("*.py")):
    rel = p.relative_to(root).with_suffix("")
    parts = list(rel.parts)
    mod = ".".join(parts[:-1]) if parts[-1] == "__init__" else ".".join(parts)
    if mod:
        module_files[mod] = p

def collect_exports(path):
    src = path.read_text(encoding="utf-8")
    tree = ast.parse(src, filename=str(path), feature_version=(3, 10))
    names = set()
    star_imports = []
    for node in tree.body:
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            names.add(node.name)
        elif isinstance(node, ast.Assign):
            for t in node.targets:
                for sub in ast.walk(t):
                    if isinstance(sub, ast.Name):
                        names.add(sub.id)
        elif isinstance(node, ast.AnnAssign) and isinstance(node.target, ast.Name):
            names.add(node.target.id)
        elif isinstance(node, ast.Import):
            for alias in node.names:
                names.add(alias.asname or alias.name.split(".")[0])
        elif isinstance(node, ast.ImportFrom):
            for alias in node.names:
                if alias.name == "*":
                    if node.module:
                        star_imports.append(node.module)
                else:
                    names.add(alias.asname or alias.name)
        elif isinstance(node, (ast.If, ast.Try, ast.With, ast.For)):
            for sub in ast.walk(node):
                if isinstance(sub, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
                    names.add(sub.name)
                elif isinstance(sub, ast.Assign):
                    for t in sub.targets:
                        if isinstance(t, ast.Name):
                            names.add(t.id)
                elif isinstance(sub, ast.AnnAssign) and isinstance(sub.target, ast.Name):
                    names.add(sub.target.id)
                elif isinstance(sub, ast.Import):
                    for alias in sub.names:
                        names.add(alias.asname or alias.name.split(".")[0])
                elif isinstance(sub, ast.ImportFrom):
                    for alias in sub.names:
                        if alias.name == "*":
                            if sub.module:
                                star_imports.append(sub.module)
                        else:
                            names.add(alias.asname or alias.name)
    return names, star_imports

exports = {}
stars = {}
for mod, path in module_files.items():
    ex, st = collect_exports(path)
    exports[mod] = ex
    stars[mod] = st

changed = True
while changed:
    changed = False
    for mod, st_list in stars.items():
        for target in st_list:
            if target in exports:
                before = len(exports[mod])
                exports[mod] |= exports[target]
                if len(exports[mod]) > before:
                    changed = True

def resolve_module(cur_mod, cur_is_pkg, level, mod_name):
    if level == 0:
        return mod_name or ""
    parts = cur_mod.split(".") if cur_mod else []
    if not cur_is_pkg and parts:
        parts = parts[:-1]
    up = level - 1
    if up > len(parts):
        return ""
    base = parts[:len(parts) - up] if up > 0 else parts
    if mod_name:
        base = base + mod_name.split(".")
    return ".".join(base)

top_pkgs = {m.split(".")[0] for m in module_files}
import_errors = []
for mod, path in sorted(module_files.items()):
    is_pkg = path.name == "__init__.py"
    src = path.read_text(encoding="utf-8")
    tree = ast.parse(src, filename=str(path), feature_version=(3, 10))
    for node in ast.walk(tree):
        if isinstance(node, ast.ImportFrom):
            target = resolve_module(mod, is_pkg, node.level, node.module)
            if target not in module_files:
                if node.level > 0 or (target and target.split(".")[0] in top_pkgs):
                    import_errors.append(f"{path}:{node.lineno}: local module '{target}' not found")
                continue
            for alias in node.names:
                if alias.name == "*":
                    continue
                submod = f"{target}.{alias.name}"
                if alias.name not in exports[target] and submod not in module_files:
                    import_errors.append(f"{path}:{node.lineno}: cannot import '{alias.name}' from '{target}'")

if import_errors:
    for err in import_errors:
        print(f"BOT IMPORT VIOLATION: {err}")
    sys.exit(1)
PYEOF
  then
    echo "PASS: All bundled bot/*.py files passed Python 3.10 AST, f-string & internal import validation."
  else
    echo "FAILED: Bundled bot/*.py files failed Python 3.10 / internal import check."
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
