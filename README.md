<p align="center">
  <img src="docs/assets/banner.png" alt="OCI-MonitorAnything" width="100%" />
</p>

<p align="center">
  <a href="https://github.com/whxxyu/OCI-MonitorAnything/releases/latest"><img src="https://img.shields.io/github/v/release/whxxyu/OCI-MonitorAnything?display_name=tag&labelColor=0f172a&color=0284c7" alt="Release" /></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/badge/Go-1.25-38bdf8?labelColor=0f172a" alt="Go 1.25" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-64748b?labelColor=0f172a" alt="MIT License" /></a>
</p>

<p align="center">
  Self-hosted control plane, Always Free cost guard, and interactive Telegram bot for <strong>Oracle Cloud Infrastructure (OCI)</strong>.<br />
  Runs on <strong>1 server (All-in-One)</strong> or scales to <strong>2..N servers</strong> across regions and tenancies in under 25 MB RAM.
</p>

<p align="center">
  <img src="docs/assets/dashboard-overview-demo.png" alt="Overview Dashboard" width="100%" />
</p>

---

## Highlights

- **1-Instance & Multi-Instance Universal** — Deploy All-in-One on a single Always Free VM or connect multiple OCI instances across different regions and separate tenancies.
- **100% Native Go OCI FinOps (`oci-go-sdk/v65`)** — Authenticates via Instance Principal (`IMDSv2`) with automatic **Free Tier (`2 OCPU / 12 GB`) vs PAYG (`4 OCPU / 24 GB`)** detection. No API keys on disk, no Python runtime, no OCI CLI.
- **Automatic `$0.01` Budget Guard + Manual Edit** — Auto-detects your OCI Console owner email and creates an idempotent `$0.01` budget alert (`oci-monitor-anything-free-guard`). Adjust anytime via Web UI, Telegram (`/budget`), or CLI (`--setup-budget`).
- **7-Day OCI Idle Reclaim Protection** — Monitors official OCI `p95` CPU & RAM metrics against Oracle's `20%` reclaim threshold.
- **Single-Binary Embedded UI (`~9 MB`)** — Full bilingual (`EN` / `ID`) React NOC dashboard embedded directly inside `oci-noc-hub`, paired with a static `oci-noc-agent` (`linux/arm64` & `linux/amd64`).
- **Telegram Bot & Zero-Trust Mini App** — Instant inline navigation across 13 commands, native HTML tables, Go-rendered `1080×840` PNG telemetry digests, Daily Free-Tier Reports, and HMAC-SHA256 Mini App auto-login.

---

## Quick Start

### 1. Single OCI Server (All-in-One)

**Option A — Native Binary (Recommended for full `systemd` / `journalctl` / `fail2ban` host control):**
```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one
```

<details>
<summary>HTTPS exposure options (Caddy Auto-HTTPS or existing Nginx)</summary>

**Automatic HTTPS via Caddy** (fresh OCI VM with TCP 80/443 open):
```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one --network caddy --domain monitor.example.com
```

**Existing Nginx reverse proxy** ([nginx config example](deploy/nginx/oci-monitor-anything.conf.example)):
```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one --network proxy --domain monitor.example.com
```

</details>

**Option B — Pre-Built Docker Image (`linux/arm64` & `linux/amd64`, zero build):**
```bash
curl -fsSLO https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/docker-compose.yml
# Set PANEL_PASSWORD and AGENT_TOKEN in .env (or inside docker-compose.yml), then:
docker compose up -d
```

> Pulls `ghcr.io/whxxyu/oci-monitor-anything:latest` directly with both Hub and Agent included. All OCI FinOps (`$0.01` guard, Free Tier vs PAYG, 7d idle), host CPU/RAM/Disk/Network/TCP metrics, SSL monitoring, and Telegram Bot/Mini App work out of the box without `systemd`. *(If you also want host `systemd`/`journalctl`/`fail2ban` inspection, run the Hub in Docker and install the 9 MB native agent on the host.)*

### 2. Add More OCI Servers (Multi-Instance)

Click **`+ Add Server`** inside the Web UI for a copy-pasteable command, or run on any secondary OCI server (outbound WSS only — no inbound firewall port required):

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- \
    --mode agent \
    --hub-ws wss://monitor.example.com/api/agent/ws \
    --token "<YOUR_AGENT_TOKEN>"
```

<details>
<summary>Or connect a secondary OCI server with Docker</summary>

```bash
curl -fsSLO https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/docker-compose.agent.yml
HUB_WS_URL="wss://monitor.example.com/api/agent/ws" \
AGENT_TOKEN="<YOUR_AGENT_TOKEN>" \
docker compose -f docker-compose.agent.yml up -d
```

</details>

### 3. Try Locally in Demo Mode (No OCI Account Needed)

```bash
docker run --rm -p 9105:9105 -e HUB_BIND=0.0.0.0:9105 -e COOKIE_SECURE=0 \
  ghcr.io/whxxyu/oci-monitor-anything:latest --demo --demo-nodes 2
```

Open `http://127.0.0.1:9105` and sign in with `admin` / `demo` (or clone and run `make demo`).

---

## OCI IAM Setup (2 Minutes, Zero API Keys)

Create one Dynamic Group (`oci-monitor-anything-nodes`) and one Root Compartment Policy (`oci-monitor-anything-policy`) in OCI Console:

```text
Allow dynamic-group oci-monitor-anything-nodes to read usage-reports in tenancy
Allow dynamic-group oci-monitor-anything-nodes to manage usage-budgets in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read metrics in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read instance-family in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read volume-family in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read users in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read limits in tenancy
```

Verify all 8 OCI checks immediately from your server:

```bash
oci-noc-agent --check-oci
```

> The **FinOps** tab in the Web UI auto-fills your instance's exact `instance.id` via IMDSv2 with 1-click Copy buttons. See **[docs/oci-iam-setup.md](docs/oci-iam-setup.md)** for full instructions and a strict read-only option.

---

## Screenshots

### FinOps & Always Free Cost Guard

30-day OCI Usage API billing chart, monthly A1 free-hour burn projection, 7-day Idle Guardrail, Auto-Fill IAM guide, and editable `$0.01` OCI Budget Guard.

<img src="docs/assets/dashboard-finops-demo.png" alt="FinOps & Always Free Cost Guard" width="100%" />

### Compute Telemetry & Fleet Comparison

Multi-range charts (`15m`–`30d`), adaptive 1-node or multi-node comparison, per-core load bars, and searchable top processes linked directly to live `journalctl` logs.

<img src="docs/assets/dashboard-compute-demo.png" alt="Compute Telemetry & Fleet Comparison" width="100%" />

### Telegram Native Go Visual Digest (`1080×840` PNG)

Rendered natively in Go inside `oci-noc-hub` with zero browser overhead. Trigger via `/digest` or schedule daily.

<img src="docs/assets/telemetry-digest-demo.png" alt="Telegram Native Go Visual Digest" width="100%" />

---

## Telegram Bot & Zero-Trust Mini App

Add `TG_BOT_TOKEN`, `TG_BOT_USERNAME`, and `TG_CHAT_ID` to `/etc/oci-monitor-anything/hub.env` to enable instant interactive commands, daily Always Free billing verification, and passwordless Mini App auto-login strictly restricted to your whitelisted Telegram ID.

<details>
<summary>View all 13 Telegram commands</summary>

| Command | Description |
|---|---|
| `/start` · `/status` | Live Command Deck overview (Health Score, MTD spend, SSL, RTT, fleet matrix) |
| `/compute` | CPU, RAM, load average, uptime, and top processes |
| `/storage` | Boot volume usage, Disk I/O, and 1-tap `journalctl` 200M vacuum |
| `/finops` | OCI Usage API spend, A1 burn rate, Always Free quotas, and budget guards |
| `/daily` | Deliver today's Daily Free-Tier Report on demand |
| `/budget <node> <amount> [email]` | Create or update an OCI Budget Guard right from Telegram |
| `/ssl` | HTTPS TTFB leaderboard and TLS certificate expiry timeline |
| `/network` | Inter-region RTT mesh, Cloudflare/OCI API reachability, and VNIC traffic |
| `/services` | Monitored systemd service states across all connected servers |
| `/security` | Active alerts, SSH sessions, failed SSH (24h), and Fail2ban bans |
| `/ops` · `/controls` | Server controls: `nginx -t && reload`, journal vacuum, OCI sync & SSL sweep |
| `/settings` · `/lang` | Bot settings: live EN/ID switcher & daily report schedule toggle/hour |
| `/digest [1h\|6h\|24h]` | Send the `1080×840` mobile-first PNG telemetry digest (embedded Inter + JetBrains Mono) |

</details>

---

## Architecture

```mermaid
flowchart LR
    subgraph OCI_1["OCI Instance #1 (All-in-One or Hub)"]
        HUB["oci-noc-hub (~9.7 MB)<br/>Embedded UI · SQLite WAL · SSE · Telegram Bot"]
        AG1["oci-noc-agent (~9.0 MB)<br/>/proc · systemd · Native Go OCI SDK"]
        AG1 -- "ws://127.0.0.1:9105/api/agent/ws" --> HUB
    end

    subgraph OCI_N["Optional OCI Instances #2..N"]
        AGN["oci-noc-agent (~9.0 MB)<br/>Outbound WSS · Instance Principal"]
        AGN -- "wss://monitor.example.com/api/agent/ws" --> HUB
    end

    AG1 -. "IMDSv2 Instance Principal" .-> OCIAPI["OCI Native APIs<br/>Usage · Budgets · Monitoring · Compute · Limits · IAM"]
    AGN -. "IMDSv2 Instance Principal" .-> OCIAPI
    HUB <--> USER["Web NOC Dashboard & Telegram Mini App"]
```

---

## Documentation

| Guide | Purpose |
|---|---|
| **[AGENTS.md](AGENTS.md)** | Deterministic install, verification, and ops playbook for AI agents |
| **[docs/oci-iam-setup.md](docs/oci-iam-setup.md)** | Step-by-step OCI Dynamic Group & Policy setup (zero API keys) |
| **[docs/telegram-bot-setup.md](docs/telegram-bot-setup.md)** | BotFather setup, commands, Daily Report & Mini App auto-login |
| **[docs/architecture.md](docs/architecture.md)** | Deep dive into Hub/Agent RPC, SQLite WAL, OCI SDK & security model |
| **[.env.hub.example](.env.hub.example)** · **[.env.agent.example](.env.agent.example)** | Complete configuration reference for Hub and Agent |
| **[CHANGELOG.md](CHANGELOG.md)** · **[SECURITY.md](SECURITY.md)** | Release history and vulnerability reporting policy |

---

## Upgrading

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --upgrade
```

Creates a SQLite backup, verifies SHA256 checksums, swaps binaries atomically, preserves `/etc/oci-monitor-anything/*.env`, and restarts services.

---

## License

Released under the **[MIT License](LICENSE)** © 2026 [whxxyu](https://github.com/whxxyu).
