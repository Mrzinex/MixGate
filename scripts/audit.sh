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
import builtins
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

shadow_errors = []
for mod, path in sorted(module_files.items()):
    src = path.read_text(encoding="utf-8")
    tree = ast.parse(src, filename=str(path), feature_version=(3, 10))
    mod_imported = set()
    for node in tree.body:
        if isinstance(node, ast.Import):
            for alias in node.names:
                mod_imported.add(alias.asname or alias.name.split(".")[0])
        elif isinstance(node, ast.ImportFrom):
            for alias in node.names:
                if alias.name == "*":
                    target = resolve_module(mod, path.name == "__init__.py", node.level, node.module)
                    if target in exports:
                        mod_imported |= exports[target]
                else:
                    mod_imported.add(alias.asname or alias.name)
    for fn in ast.walk(tree):
        if not isinstance(fn, (ast.FunctionDef, ast.AsyncFunctionDef)):
            continue
        local_imps = []
        loads = []
        def walk_fn(n):
            if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)) and n is not fn:
                return
            if isinstance(n, ast.Import):
                for alias in n.names:
                    local_imps.append((n.lineno, alias.asname or alias.name.split(".")[0]))
            elif isinstance(n, ast.ImportFrom):
                for alias in n.names:
                    if alias.name != "*":
                        local_imps.append((n.lineno, alias.asname or alias.name))
            elif isinstance(n, ast.Name) and isinstance(n.ctx, ast.Load):
                loads.append((n.lineno, n.id))
            for child in ast.iter_child_nodes(n):
                walk_fn(child)
        walk_fn(fn)
        first_imp = {}
        for ln, nm in local_imps:
            first_imp.setdefault(nm, ln)
            if nm in mod_imported:
                shadow_errors.append(f"{path}:{ln}: local import '{nm}' in {fn.name}() shadows module-level import")
        for load_ln, nm in loads:
            if nm in first_imp and load_ln < first_imp[nm]:
                shadow_errors.append(f"{path}:{load_ln}: '{nm}' referenced in {fn.name}() before local import at line {first_imp[nm]}")

if shadow_errors:
    for err in shadow_errors:
        print(f"BOT SHADOW VIOLATION: {err}")
    sys.exit(1)

builtin_names = set(dir(builtins)) | {
    "__name__", "__file__", "__doc__", "__package__", "__spec__",
    "__builtins__", "__cached__", "__loader__", "__annotations__", "__path__",
}

def collect_scope_assigned(nodes):
    assigned = set()
    for n in nodes:
        if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            assigned.add(n.name)
            continue
        if isinstance(n, ast.Import):
            for a in n.names:
                assigned.add(a.asname or a.name.split(".")[0])
        elif isinstance(n, ast.ImportFrom):
            for a in n.names:
                if a.name != "*":
                    assigned.add(a.asname or a.name)
        elif isinstance(n, ast.Assign):
            for t in n.targets:
                for sub in ast.walk(t):
                    if isinstance(sub, ast.Name) and isinstance(sub.ctx, ast.Store):
                        assigned.add(sub.id)
        elif isinstance(n, ast.AnnAssign) and isinstance(n.target, ast.Name):
            assigned.add(n.target.id)
        elif isinstance(n, ast.AugAssign) and isinstance(n.target, ast.Name):
            assigned.add(n.target.id)
        elif isinstance(n, (ast.For, ast.AsyncFor)):
            for sub in ast.walk(n.target):
                if isinstance(sub, ast.Name) and isinstance(sub.ctx, ast.Store):
                    assigned.add(sub.id)
            assigned |= collect_scope_assigned(n.body) | collect_scope_assigned(n.orelse)
        elif isinstance(n, (ast.With, ast.AsyncWith)):
            for item in n.items:
                if item.optional_vars is not None:
                    for sub in ast.walk(item.optional_vars):
                        if isinstance(sub, ast.Name) and isinstance(sub.ctx, ast.Store):
                            assigned.add(sub.id)
            assigned |= collect_scope_assigned(n.body)
        elif isinstance(n, (ast.If, ast.While)):
            assigned |= collect_scope_assigned(n.body) | collect_scope_assigned(n.orelse)
        elif isinstance(n, ast.Try):
            assigned |= collect_scope_assigned(n.body) | collect_scope_assigned(n.orelse) | collect_scope_assigned(n.finalbody)
            for h in n.handlers:
                if h.name:
                    assigned.add(h.name)
                assigned |= collect_scope_assigned(h.body)
        elif isinstance(n, (ast.Global, ast.Nonlocal)):
            assigned |= set(n.names)
        for sub in ast.walk(n):
            if isinstance(sub, ast.NamedExpr) and isinstance(sub.target, ast.Name):
                assigned.add(sub.target.id)
    return assigned

def check_undef_scope(node, scopes, path, undef_errors):
    if isinstance(node, ast.If) and isinstance(node.test, ast.Constant) and node.test.value is False:
        for stmt in node.orelse:
            check_undef_scope(stmt, scopes, path, undef_errors)
        return
    if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
        for d in node.decorator_list:
            check_undef_scope(d, scopes, path, undef_errors)
        for d in node.args.defaults + node.args.kw_defaults:
            if d is not None:
                check_undef_scope(d, scopes, path, undef_errors)
        if node.returns is not None:
            check_undef_scope(node.returns, scopes, path, undef_errors)
        for arg in node.args.posonlyargs + node.args.args + node.args.kwonlyargs:
            if arg.annotation is not None:
                check_undef_scope(arg.annotation, scopes, path, undef_errors)
        local = {a.arg for a in node.args.posonlyargs + node.args.args + node.args.kwonlyargs}
        if node.args.vararg:
            local.add(node.args.vararg.arg)
        if node.args.kwarg:
            local.add(node.args.kwarg.arg)
        local |= collect_scope_assigned(node.body)
        new_scopes = scopes + [local]
        for stmt in node.body:
            check_undef_scope(stmt, new_scopes, path, undef_errors)
        return
    if isinstance(node, ast.ClassDef):
        for d in node.decorator_list:
            check_undef_scope(d, scopes, path, undef_errors)
        for b in node.bases:
            check_undef_scope(b, scopes, path, undef_errors)
        for kw in node.keywords:
            check_undef_scope(kw.value, scopes, path, undef_errors)
        cls_scope = collect_scope_assigned(node.body)
        for stmt in node.body:
            check_undef_scope(stmt, scopes + [cls_scope], path, undef_errors)
        return
    if isinstance(node, ast.Lambda):
        for d in node.args.defaults + node.args.kw_defaults:
            if d is not None:
                check_undef_scope(d, scopes, path, undef_errors)
        local = {a.arg for a in node.args.posonlyargs + node.args.args + node.args.kwonlyargs}
        if node.args.vararg:
            local.add(node.args.vararg.arg)
        if node.args.kwarg:
            local.add(node.args.kwarg.arg)
        check_undef_scope(node.body, scopes + [local], path, undef_errors)
        return
    if isinstance(node, (ast.ListComp, ast.SetComp, ast.GeneratorExp, ast.DictComp)):
        comp_local = set()
        cur_scopes = scopes + [comp_local]
        for gen in node.generators:
            check_undef_scope(gen.iter, cur_scopes, path, undef_errors)
            for sub in ast.walk(gen.target):
                if isinstance(sub, ast.Name) and isinstance(sub.ctx, ast.Store):
                    comp_local.add(sub.id)
            for cond in gen.ifs:
                check_undef_scope(cond, cur_scopes, path, undef_errors)
        if isinstance(node, ast.DictComp):
            check_undef_scope(node.key, cur_scopes, path, undef_errors)
            check_undef_scope(node.value, cur_scopes, path, undef_errors)
        else:
            check_undef_scope(node.elt, cur_scopes, path, undef_errors)
        return
    if isinstance(node, ast.Name) and isinstance(node.ctx, ast.Load):
        if node.id not in builtin_names and not any(node.id in s for s in scopes):
            undef_errors.append(f"{path}:{node.lineno}: undefined name '{node.id}'")
        return
    for child in ast.iter_child_nodes(node):
        check_undef_scope(child, scopes, path, undef_errors)

undef_errors = []
for mod, path in sorted(module_files.items()):
    src = path.read_text(encoding="utf-8")
    tree = ast.parse(src, filename=str(path), feature_version=(3, 10))
    mod_scope = set(exports[mod]) | collect_scope_assigned(tree.body)
    for stmt in tree.body:
        check_undef_scope(stmt, [mod_scope], path, undef_errors)

if undef_errors:
    for err in undef_errors:
        print(f"BOT UNDEFINED NAME VIOLATION: {err}")
    sys.exit(1)
PYEOF
  then
    echo "PASS: All bundled bot/*.py files passed Python 3.10 AST, f-string & internal import validation."
  else
    echo "FAILED: Bundled bot/*.py files failed Python 3.10 / internal import check."
    FAILURES=$((FAILURES + 1))
  fi
}

check_zero_mojibake() {
  local py_bin=""
  if command -v python3 >/dev/null 2>&1 && python3 -c "import sys" >/dev/null 2>&1; then
    py_bin="python3"
  elif command -v python >/dev/null 2>&1 && python -c "import sys" >/dev/null 2>&1; then
    py_bin="python"
  fi
  if [[ -z "${py_bin}" ]]; then
    echo "FAILED: python3/python not found to verify UTF-8 mojibake guard."
    FAILURES=$((FAILURES + 1))
    return
  fi
  if "${py_bin}" - <<'PYEOF'
import pathlib
import sys

patterns = [
    "\u0638\u067e",
    "\u0637\u00a7",
    "\u0637\u00b1",
    "\u0637\u00b3",
    "\u063a\u0152",
    "\u0637\u00a8",
    "\u0637\u00af",
    "\u0638\u02c6",
    "\u0622\u00b7",
    "\u00e2\u02c6",
    "\u00e2\u20ac",
    "\u00c3",
]
exts = {".go", ".html", ".js", ".ts", ".tsx", ".css"}
roots = [pathlib.Path("internal/subserver"), pathlib.Path("web/src")]
hits = []
for root in roots:
    if not root.exists():
        continue
    for p in sorted(root.rglob("*")):
        if not p.is_file() or p.suffix not in exts:
            continue
        try:
            text = p.read_text(encoding="utf-8")
        except UnicodeDecodeError as e:
            hits.append(f"{p}: invalid UTF-8 ({e})")
            continue
        for lineno, line in enumerate(text.splitlines(), 1):
            for pat in patterns:
                if pat in line:
                    hits.append(f"{p}:{lineno}: mojibake sequence {pat!r}")
                    break

if hits:
    for h in hits[:20]:
        print(f"MOJIBAKE VIOLATION: {h}")
    sys.exit(1)
PYEOF
  then
    echo "PASS: Zero UTF-8 / Windows-1256 mojibake sequences in internal/subserver/ and web/src/."
  else
    echo "FAILED: Mojibake encoding corruption detected in internal/subserver/ or web/src/."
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
check_zero_mojibake

if [[ "${FAILURES}" -gt 0 ]]; then
  echo "AUDIT FAILED (${FAILURES} check group(s) failed)."
  exit 1
fi

echo "ALL AUDIT CHECKS PASSED."
