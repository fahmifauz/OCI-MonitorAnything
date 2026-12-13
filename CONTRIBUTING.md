# Contributing to OCI-MonitorAnything

Thank you for your interest in improving **OCI-MonitorAnything**!

## Development Prerequisites

- **Go** `1.27+` (with `gcc` / C toolchain for `github.com/mattn/go-sqlite3`)
- **Node.js** `22+` and `npm`

## Quick Local Workflow

1. Fork and clone the repository:
   ```bash
   git clone https://github.com/whxxyu/OCI-MonitorAnything.git
   cd OCI-MonitorAnything
   ```

2. Run the standalone demo server (no OCI account required):
   ```bash
   make demo
   # Opens at http://127.0.0.1:9105 (login: admin / demo)
   ```

3. For hot-reload frontend development against a running Hub (`127.0.0.1:9105`):
   ```bash
   cd frontend && npm run dev
   ```

4. Run static checks & builds before opening a PR:
   ```bash
   make test
   make all
   ```

## Guidelines

- **Universal 1-to-N Support:** Never assume 2 fixed servers or specific OCI regions. Every UI view, Telegram keyboard, and PNG chart must adapt cleanly from 1 node up to N nodes.
- **Bilingual UI (`EN` default + `ID`):** Wrap all user-facing strings in `L('English', 'Indonesian')` (React `useI18n()` / Go `telegram.L()`). Keep Indonesian copy natural, concise, and professional.
- **Zero Hardcoded Personal Data:** Never commit real IPs, domains, OCIDs, tokens, emails, or custom personal services.
- **Keep Binaries Lightweight:** Avoid heavy external runtime dependencies (Python, OCI CLI, etc.).

## Pull Requests

1. Create a focused branch (`feat/...` or `fix/...`).
2. Verify `make test` passes cleanly.
3. Include screenshots (captured via `--demo` mode) for any UI or chart changes.
