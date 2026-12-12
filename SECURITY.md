# Security Policy

## Architecture Security Model

`OCI-MonitorAnything` is designed for single-owner production Oracle Cloud deployments:

- **Zero OCI API Keys on Disk:** Authenticates to Oracle Cloud Infrastructure using OCI Instance Principal (`IMDSv2` at `169.254.169.254`), eliminating `~/.oci/config` and static private `.pem` keys.
- **Zero-Trust Telegram Mini App Auth:** Validates `window.Telegram.WebApp.initData` server-side using HMAC-SHA256 (`WebAppData` key), enforces timestamp freshness (`auth_date`), and restricts access strictly to the configured `TG_CHAT_ID`.
- **Authenticated Agent Tunnel:** Agents connect to `/api/agent/ws` using constant-time bearer token validation (`AGENT_TOKEN`).
- **Session Hardening:** Web dashboard sessions use `HttpOnly`, `SameSite=Lax`, and `Secure` (by default) cookies backed by SQLite, with per-IP login rate limiting.
- **Read-Only by Default for Sensitive Daemons:** Critical units like `sshd.service` cannot be restarted remotely. Custom units marked with `:ro` in `WATCH_SERVICES` are strictly inspect-only.

## Reporting a Vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.
Instead, use GitHub's **Private Vulnerability Reporting** feature on the repository (`Security` → `Advisories` → `Report a vulnerability`), or contact the maintainer directly.

Please include:
- A clear description of the issue and affected component (`hub`, `agent`, `telegram`, or `frontend`).
- Minimal reproduction steps or proof-of-concept.
- Potential impact assessment.

We aim to acknowledge reports within 48 hours and ship fixes promptly.
