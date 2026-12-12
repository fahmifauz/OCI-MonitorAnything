# OCI-MonitorAnything

**Flagship, zero-dependency Control Plane, FinOps Cost Guard & Interactive Telegram Bot for Oracle Cloud Infrastructure (OCI).**

Built in **Go + React + TypeScript** — ships as two tiny native binaries (**~9 MB** each) with an embedded Web UI (`//go:embed`), **100% Native Go OCI SDK** (no Python, no OCI CLI, no static API keys on disk), and scales seamlessly from **1 OCI Always Free VM (All-in-One)** to a **Multi-Region / Multi-Tenancy Fleet (2..N instances)**.

[![CI](https://github.com/whxxyu/OCI-MonitorAnything/actions/workflows/ci.yml/badge.svg)](https://github.com/whxxyu/OCI-MonitorAnything/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/whxxyu/OCI-MonitorAnything?display_name=tag)](https://github.com/whxxyu/OCI-MonitorAnything/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-06b6d4.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](backend/go.mod)

---

<p align="center">
  <img src="docs/assets/telemetry-digest-demo.png" alt="OCI-MonitorAnything Telemetry & FinOps Chart" width="100%" />
</p>

---

## Why OCI-MonitorAnything?

Running Oracle Cloud Always Free (Ampere A1 4 OCPU / 24 GB RAM / 200 GB Storage / 10 TB Egress) or PAYG instances comes with three real risks: **accidental billing**, **OCI's 7-day <20% idle reclaim policy**, and **silent SSL/service outages**.

`OCI-MonitorAnything` protects your OCI server(s) out of the box:

- **1-Instance & Multi-Instance Universal:** Run **All-in-One** on a single OCI VM, or connect **2..N servers** across different regions and separate OCI tenancies to one unified dashboard.
- **100% Native Go OCI FinOps (`oci-go-sdk/v65`):** Authentic **Instance Principal (`IMDSv2`)** auth — zero `~/.oci/config` keys, zero Python venv, zero OCI CLI.
- **Automatic `$0.01` OCI Budget Guard + Manual Edit:** Automatically detects your OCI Console email and creates an idempotent `$0.01` monthly budget + email alert rule if none exists — and lets you customize the limit/email anytime via **Web UI**, **Telegram (`/budget`)**, or **CLI (`--setup-budget`)**.
- **7-Day OCI Idle Reclaim Guardrail:** Tracks official OCI Monitoring `p95` CPU & RAM metrics against Oracle's 20% reclaim threshold.
- **Plug-and-Play Onboarding:** Built-in **Auto-Fill OCI IAM Policy card** (pre-filled with your real `instance.id` from IMDSv2 + 1-click Copy) and **`+ Add Server` 1-line command modal**.
- **Flagship Enterprise Web UI (`EN` / `ID`):** Live SSE telemetry, CPU/RAM/Load/Disk/Network interactive charts, systemd service discovery + `journalctl` log viewer, directory disk breakdown, synthetic HTTPS TTFB + TLS expiry monitor, SSH/Fail2ban security posture, and immutable audit trail.
- **Interactive Telegram Control Plane & Mini App:** Instant zero-delay inline navigation, native HTML tables, **1200×760 PNG visual digests**, automated **Daily Free-Tier Report** (`$0/mo` confirmation), and **Zero-Trust Mini App Auto-Login** (HMAC-SHA256 verified against your whitelisted Telegram ID).
- **Standalone `--demo` Mode:** Try the entire platform locally in 10 seconds with simulated anonymized OCI telemetry — no Oracle Cloud account required.

---

## Architecture

```mermaid
flowchart LR
    subgraph OCI_1["OCI Instance #1 (All-in-One or Hub)"]
        HUB["oci-noc-hub (9.7 MB)<br/>Embedded React UI · SQLite WAL · SSE<br/>Prober · Alerts · Telegram Bot"]
        AG1["oci-noc-agent (9.0 MB)<br/>/proc · systemd · Native Go OCI SDK"]
        AG1 -- "ws://127.0.0.1:9105/api/agent/ws" --> HUB
    end

    subgraph OCI_N["Optional OCI Instances #2..N (Any Region / Tenancy)"]
        AGN["oci-noc-agent (9.0 MB)<br/>IMDSv2 Instance Principal"]
        AGN -- "wss://monitor.example.com/api/agent/ws" --> HUB
    end

    AG1 -. "Instance Principal (Zero API Keys)" .-> OCIAPI["OCI APIs<br/>Usage · Budgets · Monitoring · Compute · IAM"]
    AGN -. "Instance Principal (Zero API Keys)" .-> OCIAPI

    HUB <--> USER["Web NOC Dashboard &<br/>Telegram Bot / Mini App"]
```

---

## Quick Start

### Option 1 — 1-Command Production Install (1-Instance All-in-One)

Run on your Oracle Cloud Linux VM (`arm64` Ampere A1 or `amd64`):

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one
```

With a domain & automatic HTTPS via Caddy:

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one --network caddy --domain monitor.example.com
```

With an existing Nginx reverse proxy (`deploy/nginx/oci-monitor-anything.conf.example`):

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one --network proxy --domain monitor.example.com
```

### Option 2 — Connect Additional OCI Servers (Multi-Instance)

Click **`+ Add Server`** inside the Web UI to copy your pre-filled 1-line command, or run on any secondary OCI server (any region or separate tenancy):

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- \
    --mode agent \
    --hub-ws wss://monitor.example.com/api/agent/ws \
    --token "<YOUR_AGENT_TOKEN>"
```

### Option 3 — Try Locally in Demo Mode (Zero OCI Account Needed)

```bash
git clone https://github.com/whxxyu/OCI-MonitorAnything.git
cd OCI-MonitorAnything
make demo
# Open http://127.0.0.1:9105 — login: admin / demo
```

Or with Docker Compose:

```bash
docker compose --profile demo up --build
```

Simulate 1, 2, or 3 servers: `./bin/oci-noc-hub --demo --demo-nodes 1`

---

## 2-Minute OCI IAM Setup (Zero API Keys)

To enable OCI billing, Always Free quota bars, 7-day Idle Guardrail, and automatic `$0.01` email budget guards, create **one Dynamic Group** (`oci-monitor-anything-nodes`) and **one Root Policy** (`oci-monitor-anything-policy`) in your OCI Console:

```text
Allow dynamic-group oci-monitor-anything-nodes to read usage-reports in tenancy
Allow dynamic-group oci-monitor-anything-nodes to manage usage-budgets in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read metrics in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read instance-family in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read volume-family in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read users in tenancy
```

Then verify everything in 1 command:

```bash
oci-noc-agent --check-oci
```

> **Tip:** The **FinOps** tab in the Web UI automatically detects your server's exact `instance.id` via IMDSv2 and renders a 1-click copyable IAM setup guide.
> Full walkthrough (including strict read-only option): **[docs/oci-iam-setup.md](docs/oci-iam-setup.md)**.

---

## Telegram Bot & Zero-Trust Mini App

Configure `TG_BOT_TOKEN`, `TG_BOT_USERNAME`, and `TG_CHAT_ID` in `/etc/oci-monitor-anything/hub.env` to unlock:

- **12 Interactive Commands:** `/start`, `/compute`, `/storage`, `/finops`, `/daily`, `/budget`, `/ssl`, `/network`, `/services`, `/security`, `/runbooks`, `/digest`
- **Automated Daily Free-Tier Report:** Customizable delivery hour in Web UI (**FinOps → Daily Report**)
- **Zero-Trust Mini App:** Launch the full dashboard directly from Telegram with cryptographic HMAC-SHA256 verification — zero password typing for the whitelisted owner.

Full guide: **[docs/telegram-bot-setup.md](docs/telegram-bot-setup.md)**.

---

## Upgrading Safely

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --upgrade
```

Automatically backs up your SQLite database, verifies SHA256 release checksums, atomically swaps binaries, and restarts running services while preserving `/etc/oci-monitor-anything/*.env`.

---

## Deploying with AI Agents (`AGENTS.md`)

Using **Claude Code, Gemini CLI, Codex, Cursor, or Antigravity**?
Point your agent straight to **[AGENTS.md](AGENTS.md)** — it includes exact preflight checks, non-interactive install flags for 1-instance & multi-instance setups, verification gates, troubleshooting trees, and contributor invariants.

---

## Feature Matrix

| Module | Highlights |
|---|---|
| **Overview** | Fleet health score ring, adaptive 1-node / N-node cards, live CPU sparklines, fastest endpoints, audit feed |
| **FinOps & Cost Guard** | 30-day OCI Usage API billing chart, A1 OCPU-h/GB-h monthly burn projection, 7d p95 Idle Guardrail (20% threshold), Auto-Budget `$0.01` + manual Budget modal, Auto-Fill OCI IAM guide, Daily Report scheduler |
| **Compute & Processes** | Multi-range charts (`15m`–`30d`), adaptive fleet comparison (auto-hides on 1-node), per-core bars, searchable top processes with 1-click jump to service logs |
| **Storage & Disk** | Boot volume telemetry, parallel `du` directory breakdown RPC, 1-click `journalctl --vacuum-size=200M` |
| **Services & Live Logs** | Auto-discovered systemd units + custom `WATCH_SERVICES`, live `journalctl` viewer with `Warn+`/`Error` filter, grep, live tail, audited restart |
| **Endpoints & SSL** | Continuous HTTPS synthetic probes (TTFB leaderboard, 24h uptime bars, 90-day TLS expiry alerts) |
| **Network & Ports** | Dynamic Hub ⇄ Peer inter-region RTT mesh (or Edge RTT on 1-node), VNIC RX/TX & TCP charts, searchable listening ports (`ss`) |
| **Security & Audit** | Automated alert engine, active SSH sessions, 24h failed SSH count, Fail2ban bans, reboot detection, searchable operator audit trail |
| **Runbooks** | Safe `nginx -t && reload`, journal vacuum, OCI sync, SSL sweep, live execution console |

---

## Configuration Reference

- Hub configuration template: **[.env.hub.example](.env.hub.example)**
- Agent configuration template: **[.env.agent.example](.env.agent.example)**
- Nginx reverse proxy template: **[deploy/nginx/oci-monitor-anything.conf.example](deploy/nginx/oci-monitor-anything.conf.example)**
- Caddy auto-HTTPS template: **[deploy/caddy/Caddyfile.example](deploy/caddy/Caddyfile.example)**

---

## License

Released under the **[MIT License](LICENSE)** © 2026 [whxxyu](https://github.com/whxxyu).
