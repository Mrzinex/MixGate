# Contributing to MixGate

Thank you for your interest in contributing to MixGate. Please review the guidelines below before opening a pull request.

## Engineering Standards

1. **Zero-Shell Agent Security:** Never invoke shells (`sh -c`, `bash -c`) or pass unsanitized user-controlled arguments into `os/exec` in `node_mix`, `mixel`, or Master control-plane RPC handlers. Use fixed-argument `exec.CommandContext` arrays with strict input validation.
2. **Strict Zero-Comments Policy:** Source files (`.go`, `.ts`, `.tsx`, `.css`, `.sql`, `.sh`) must contain no comments (only `//go:embed`, `//go:build`, and line-1 `#!/usr/bin/env bash` are permitted). Keep code self-documenting.
3. **Pure-Go Static Builds:** Keep Go code `CGO_ENABLED=0` compatible so binaries cross-compile cleanly for `linux/amd64`, `linux/arm64`, and `linux/arm` (`GOARM=7`).
4. **UI Consistency:** Use the shared accessible UI components in `web/src/components/ui/` (such as `Select.tsx`) rather than raw native `<select>` or `<input type="date">` elements.
5. **Bilingual Parity:** Every user-facing string in `web/src/` must include both English (`en`) and Persian (`fa`) translations in `web/src/i18n/translations.ts`.
6. **Clean, Maintainable Code & Tests:** Keep changes small, focused, and covered by unit tests where applicable. If you modify the bundled sales bot under `bot/`, include matching Python unit tests.

## Local Development Workflow

    bash scripts/audit.sh
    cd web && npm install && npx tsc --noEmit && npm run build && cd ..
    go test -race ./...
    make test
    make build-all

## Reporting Issues & Security Vulnerabilities

- Do not post real server IP addresses, domains, panel secret paths, API keys, or tokens in public issues or pull requests.
- Please report security vulnerabilities privately to the repository maintainer instead of opening a public issue.
