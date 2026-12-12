<p align="center">
  <img src="docs/assets/banner.svg" alt="OCI-MonitorAnything Banner" width="100%" />
</p>

<p align="center">
  <a href="https://github.com/whxxyu/OCI-MonitorAnything/actions/workflows/ci.yml"><img src="https://github.com/whxxyu/OCI-MonitorAnything/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/whxxyu/OCI-MonitorAnything/releases/latest"><img src="https://img.shields.io/github/v/release/whxxyu/OCI-MonitorAnything?display_name=tag&color=06b6d4" alt="Latest Release" /></a>
  <a href="https://github.com/whxxyu/OCI-MonitorAnything/releases"><img src="https://img.shields.io/badge/Arch-linux%2Farm64%20%7C%20linux%2Famd64-a855f7" alt="Supported Architectures" /></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go 1.25" /></a>
  <a href="frontend/package.json"><img src="https://img.shields.io/badge/React-19%20%2B%20TypeScript-38bdf8?logo=react&logoColor=white" alt="React 19" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-10b981.svg" alt="MIT License" /></a>
</p>

<p align="center">
  <strong>Self-hosted, single-binary Control Plane, Always Free Cost Guard &amp; Interactive Telegram NOC for Oracle Cloud Infrastructure (OCI).</strong><br/>
  Scales effortlessly from <strong>1 Always Free VM (All-in-One)</strong> to a <strong>Multi-Region / Multi-Tenancy Fleet (2..N servers)</strong> in under <strong>25 MB RAM</strong>.
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="#visual-tour">Visual Tour</a> ·
  <a href="#why-oci-monitoranything">Why This Stack</a> ·
  <a href="#2-minute-oci-iam-setup">OCI IAM Setup</a> ·
  <a href="#telegram-bot--zero-trust-mini-app">Telegram Bot</a> ·
  <a href="AGENTS.md">AI Agents (AGENTS.md)</a> ·
  <a href="docs/architecture.md">Architecture</a>
</p>

---

<p align="center">
  <img src="docs/assets/dashboard-overview-demo.png" alt="OCI-MonitorAnything Live Overview Command Deck" width="100%" />
</p>

---

## Why OCI-MonitorAnything?

Running Oracle Cloud **Always Free** (Ampere A1 `4 OCPU / 24 GB RAM / 200 GB Storage / 10 TB Egress`) or **PAYG** workloads carries three silent risks: **accidental charges**, **Oracle's 7-day `< 20%` idle reclaim policy**, and **silent TLS / daemon outages**.

Instead of deploying a 900 MB Prometheus + Grafana + Alertmanager + Python OCI CLI stack, `OCI-MonitorAnything` delivers everything purpose-built for Oracle Cloud in **two tiny Go binaries** (`~9 MB` each):

| Capability | OCI-MonitorAnything | Traditional Stack (Grafana + Prom + OCI CLI) |
|---|---|---|
| **Runtime Footprint** | **~18–25 MB RAM**, 0 external runtimes | 600 MB–1.2 GB RAM + Python venv + DB |
| **Deployment Model** | **1-command install**, embedded React SPA (`//go:embed`) | 5+ containers, manual dashboards & exporters |
| **OCI Auth & Security** | **100% Native Go Instance Principal (`IMDSv2`)** — zero API keys on disk | Static `~/.oci/config` & `.pem` private keys |
| **Always Free `$0.01` Guard** | **Auto-created + editable** from Web UI, Telegram & CLI | Manual OCI Console clicks per tenancy |
| **7d `< 20%` Idle Reclaim Check** | **Built-in** official OCI Monitoring `p95` guardrail | Not available out-of-the-box |
| **1-Node & Multi-Tenancy** | Adaptive **1-to-N** UI, dynamic peer RTT mesh | Manual datasource & panel editing |
| **Mobile & ChatOps** | **Interactive Telegram Bot + 1200×760 PNG Charts + Zero-Trust Mini App** | Basic webhook text alerts only |
| **Instant Try** | **`--demo` mode** in 10 seconds (zero OCI account needed) | Full infra setup required |

---

## Visual Tour

<table>
  <tr>
    <td width="50%">
      <strong>FinOps &amp; Always Free Cost Guard</strong><br/>
      <sub>30-day OCI Usage API billing, A1 hourly burn projection, 7d p95 Idle Guard, Auto-Fill IAM Policy &amp; editable <code>$0.01</code> Budget Guard.</sub>
      <br/><br/>
      <img src="docs/assets/dashboard-finops-demo.png" alt="FinOps & Always Free Cost Guard" width="100%" />
    </td>
    <td width="50%">
      <strong>Compute Fleet Comparison &amp; Processes</strong><br/>
      <sub>Adaptive 1-node or multi-node overlay charts (<code>15m</code>–<code>30d</code>), per-core load bars, and searchable processes linked straight to live logs.</sub>
      <br/><br/>
      <img src="docs/assets/dashboard-compute-demo.png" alt="Compute Fleet Comparison" width="100%" />
    </td>
  </tr>
  <tr>
    <td colspan="2">
      <strong>Native Go Telegram Visual Digest (1200×760 PNG)</strong><br/>
      <sub>Rendered directly inside <code>oci-noc-hub</code> in milliseconds — zero headless browser needed on your server. Delivered on-demand via <code>/digest</code> or scheduled daily.</sub>
      <br/><br/>
      <img src="docs/assets/telemetry-digest-demo.png" alt="Native Go PNG Visual Telemetry Digest" width="100%" />
    </td>
  </tr>
</table>

---

## Architecture

```mermaid
flowchart LR
    subgraph OCI_1["OCI Instance #1 (All-in-One or Hub)"]
        HUB["oci-noc-hub (~9.7 MB)<br/>Embedded React UI · SQLite WAL · SSE<br/>Prober · Alerts · Telegram Bot & PNG Charts"]
        AG1["oci-noc-agent (~9.0 MB)<br/>/proc · systemd · Native Go OCI SDK"]
        AG1 -- "ws://127.0.0.1:9105/api/agent/ws" --> HUB
    end

    subgraph OCI_N["Optional OCI Instances #2..N (Any Region / Separate Tenancy)"]
        AGN["oci-noc-agent (~9.0 MB)<br/>IMDSv2 Instance Principal · Outbound WSS Only"]
        AGN -- "wss://monitor.example.com/api/agent/ws" --> HUB
    end

    AG1 -. "Instance Principal (Zero API Keys)" .-> OCIAPI["OCI Native APIs<br/>Usage · Budgets · Monitoring · Compute · IAM"]
    AGN -. "Instance Principal (Zero API Keys)" .-> OCIAPI

    HUB <--> USER["Web NOC Dashboard (EN / ID)<br/>Telegram Bot & Zero-Trust Mini App"]
```

> Full technical specification (WebSocket RPC frames, SQLite WAL retention, HMAC-SHA256 Mini App auth, and Native Go SDK calls): **[docs/architecture.md](docs/architecture.md)**.

---

## Quick Start

### 1. Single OCI Server — All-in-One (Recommended)

Works on **Ubuntu / Debian / Oracle Linux** (`arm64` Ampere A1 or `amd64`). Downloads verified release binaries from GitHub Releases and sets up `systemd` automatically:

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one
```

<details>
<summary><strong>Exposure options: Caddy Auto-HTTPS or Existing Nginx Reverse Proxy</strong></summary>

**Automatic HTTPS via Caddy** (fresh OCI VM with ports 80/443 open):
```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one --network caddy --domain monitor.example.com
```

**Behind existing Nginx / Cloudflare Tunnel** (see [deploy/nginx/oci-monitor-anything.conf.example](deploy/nginx/oci-monitor-anything.conf.example)):
```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --mode all-in-one --network proxy --domain monitor.example.com
```

</details>

### 2. Multi-Instance — Add Any Additional OCI Server

Click **`+ Add Server`** in the sidebar of your Web UI to copy your pre-filled 1-line command, or run on any secondary OCI VM (same or different OCI region/tenancy — **no inbound firewall ports needed on the agent**):

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- \
    --mode agent \
    --hub-ws wss://monitor.example.com/api/agent/ws \
    --token "<YOUR_AGENT_TOKEN>"
```

### 3. Try Instantly in Standalone `--demo` Mode (Zero OCI Account Needed)

```bash
git clone https://github.com/whxxyu/OCI-MonitorAnything.git
cd OCI-MonitorAnything
make demo
# Open http://127.0.0.1:9105 — credentials: admin / demo
```

Or with Docker Compose:
```bash
docker compose --profile demo up --build
```
*(Pass `--demo-nodes 1`, `2`, or `3` to preview single-node vs multi-node adaptive layouts.)*

---

## 2-Minute OCI IAM Setup

`OCI-MonitorAnything` talks directly to Oracle Cloud APIs via **Instance Principal (`IMDSv2`)** — zero static API keys on disk.

Create **one Dynamic Group** (`oci-monitor-anything-nodes`) and **one Root Compartment Policy** (`oci-monitor-anything-policy`):

```text
Allow dynamic-group oci-monitor-anything-nodes to read usage-reports in tenancy
Allow dynamic-group oci-monitor-anything-nodes to manage usage-budgets in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read metrics in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read instance-family in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read volume-family in tenancy
Allow dynamic-group oci-monitor-anything-nodes to read users in tenancy
```

Then run the built-in 7-point preflight verifier on your OCI server:

```bash
oci-noc-agent --check-oci
```

> **Plug-and-Play Tip:** Open the **FinOps** tab in the Web UI — it auto-reads your real `instance.id` via IMDSv2 and shows a pre-filled **Auto-Fill IAM Card** with 1-click Copy buttons!
> Complete guide (including strict read-only policy option): **[docs/oci-iam-setup.md](docs/oci-iam-setup.md)**.

### Automatic `$0.01` Budget Guard + Manual Edit

With `AUTO_SETUP_BUDGET=1` (enabled by default), the agent checks for active OCI budgets on your tenancy:
- If an active budget already exists, it leaves it untouched.
- If none exists, it auto-detects your OCI Console owner email via IAM and creates **`oci-monitor-anything-free-guard`** (`0.01` monthly) + email alert **`oci-monitor-anything-spend-alert`** (`ACTUAL >= 0.01`).
- Edit the limit or recipient email anytime via **Web UI (`FinOps → Edit Budget`)**, **Telegram (`/budget <node> <amount> [email]`)**, or **CLI (`oci-noc-agent --setup-budget --amount 1.00`)**.

---

## Telegram Bot & Zero-Trust Mini App

Set `TG_BOT_TOKEN`, `TG_BOT_USERNAME`, and `TG_CHAT_ID` in `/etc/oci-monitor-anything/hub.env` to unlock a full ChatOps Command Deck:

- **Instant Zero-Delay Navigation:** Native inline keyboard switching across Overview, Compute, Storage, FinOps, SSL, Network, Services, Security, and Runbooks.
- **Native HTML Tables & 1-Tap Copy IP:** Clean fleet matrices, collapsible details, and instant visual PNG digests (`/digest`).
- **Daily Free-Tier Report:** Automated morning confirmation (`$0/mo` status, A1 quotas, 7d idle safety, and email budget guards) with delivery hour editable right in the Web UI.
- **Zero-Trust Mini App Auto-Login:** Opens the full Web Dashboard inside Telegram with server-side HMAC-SHA256 `initData` verification strictly restricted to `TG_CHAT_ID` — no password prompt for the owner.

<details>
<summary><strong>All 12 Telegram Bot Commands</strong></summary>

| Command | Action |
|---|---|
| `/start` · `/status` | Live Command Deck (Health Score, MTD spend, SSL, RTT, fleet matrix) |
| `/compute` | CPU, RAM, load average, uptime & top processes |
| `/storage` | Boot volume utilization, Disk I/O & 1-tap `journalctl` 200M vacuum |
| `/finops` | OCI Usage API spend, A1 burn rate, Always Free quotas & budget guards |
| `/daily` | Send today's Daily Free-Tier Report on demand |
| `/budget <node> <amount> [email]` | Create or update an OCI Budget Guard right from Telegram |
| `/ssl` | HTTPS TTFB leaderboard & TLS certificate expiry timeline |
| `/network` | Inter-region RTT mesh, Cloudflare/OCI API reachability & VNIC traffic |
| `/services` | Monitored systemd unit status across all connected servers |
| `/security` | Active alerts, SSH sessions, failed SSH (24h) & Fail2ban bans |
| `/runbooks` | Remote `nginx -t && reload`, journal vacuum, OCI sync & SSL sweep |
| `/digest [1h\|6h\|24h]` | Render and send the 1200×760 PNG telemetry & FinOps chart |

</details>

Full setup walkthrough: **[docs/telegram-bot-setup.md](docs/telegram-bot-setup.md)**.

---

## Safe Zero-Downtime Upgrades

```bash
curl -fsSL https://raw.githubusercontent.com/whxxyu/OCI-MonitorAnything/main/scripts/install.sh \
  | sudo bash -s -- --upgrade
```

Automatically creates a SQLite backup, verifies SHA256 release checksums, atomically replaces binaries, preserves `/etc/oci-monitor-anything/*.env`, and restarts services.

---

## Built for AI Agents (`AGENTS.md`)

Deploying with **Claude Code, Gemini CLI, Codex, Cursor, OpenHands, or Antigravity**?
Point your agent straight to **[AGENTS.md](AGENTS.md)** — it contains preflight probes, exact non-interactive CLI flags for 1-instance & multi-instance setups, verification gates, troubleshooting trees, and contributor invariants.

---

## Complete Feature Matrix

| Module | Highlights |
|---|---|
| **Overview** | Health Score ring (`0–100`), adaptive 1-node / N-node cards, live CPU wave sparklines, fastest endpoints, audit trail |
| **FinOps & Always Free** | 30-day Usage API chart, A1 `OCPU-h` / `GB-h` burn projection, 7d `p95` Idle Guardrail (`20%` line), Auto-Budget `$0.01` + modal editor, Auto-Fill IAM guide, Daily Report scheduler |
| **Compute & Processes** | `15m`–`30d` interactive charts, adaptive fleet comparison (auto-hides on 1-node), per-core bars, searchable processes → 1-click service logs |
| **Storage & Disk** | Boot volume telemetry, parallel `du` directory breakdown RPC, 1-click `journalctl --vacuum-size=200M` |
| **Services & Live Logs** | Auto-discovered active/enabled systemd units + custom `WATCH_SERVICES`, live `journalctl` viewer (`Warn+` / `Error` filter, grep, live tail, audited restart) |
| **Endpoints & SSL** | Continuous HTTPS synthetic probes (TTFB leaderboard, 24h uptime strips, 90-day TLS expiry alerts) |
| **Network & Ports** | Dynamic Hub ⇄ Peer inter-region RTT mesh (or Edge RTT on 1-node), VNIC RX/TX & TCP charts, searchable listening ports (`ss`) |
| **Security & Audit** | Automated bilingual alert engine, active SSH sessions, 24h failed SSH, Fail2ban bans, reboot check, searchable operator audit log |
| **Actions & Maintenance** | Audited `nginx -t && reload`, journal vacuum, OCI sync, SSL sweep, live console output |
| **Bilingual & Themes** | Instant topbar `EN` / `ID` language switcher, Dark / Light theme toggle, `⌘K` Command Palette |

---

## Configuration Templates

- Hub config: **[.env.hub.example](.env.hub.example)**
- Agent config: **[.env.agent.example](.env.agent.example)**
- Nginx reverse proxy (WSS + SSE + rate limit): **[deploy/nginx/oci-monitor-anything.conf.example](deploy/nginx/oci-monitor-anything.conf.example)**
- Caddy Auto-HTTPS: **[deploy/caddy/Caddyfile.example](deploy/caddy/Caddyfile.example)**
- Docker & Compose: **[Dockerfile](Dockerfile)** · **[docker-compose.yml](docker-compose.yml)**

---

## Contributing & Security

- Contributions are warmly welcome — see **[CONTRIBUTING.md](CONTRIBUTING.md)** and **[CHANGELOG.md](CHANGELOG.md)**.
- Security architecture & private vulnerability reporting: **[SECURITY.md](SECURITY.md)**.
- Community guidelines: **[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)**.

---

<p align="center">
  Released under the <a href="LICENSE"><strong>MIT License</strong></a> © 2026 <a href="https://github.com/whxxyu">whxxyu</a>.<br/>
  <sub>If this saves your Oracle Cloud Always Free instances from surprise bills or idle reclaim, consider leaving a ⭐!</sub>
</p>
