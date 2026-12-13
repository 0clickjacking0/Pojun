<div align="center">

[🇨🇳 中文](README.md) | **🇬🇧 English** | [🇷🇺 Русский](README.ru.md) | [🇯🇵 日本語](README.ja.md) | [🇰🇷 한국어](README.ko.md)

<img src="screenshots/en/pojun-dashboard.png" width="720" alt="Pojun Console — Dashboard"/>

# Pojun — AI-Powered Autonomous Penetration Testing Platform

**From a one-line objective to a deliverable vulnerability report**

[![Release](https://img.shields.io/github/v/release/chu0119/Pojun?label=Release&color=red)](https://github.com/chu0119/Pojun/releases)
[![CI](https://img.shields.io/github.com/chu0119/Pojun/actions/workflows/ci.yml/badge.svg)](https://github.com/chu0119/Pojun/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Docker-lightgrey)
![Docker](https://img.shields.io/badge/Docker-ghcr.io-2496ED?logo=docker&logoColor=white)

**Go monolith backend** · **Next.js embedded frontend** · **PostgreSQL** · **Multi-agent autonomous execution** · **Full-chain evidence trail**

</div>

---

## What is Pojun?

Pojun is an **AI-powered autonomous penetration testing platform** that manages the full lifecycle from objective decomposition through exploitation to deliverable reporting — within authorized scope, with full evidence, and with honest terminal states.

Most "AI + scanner" tools stop at running scans and accepting whatever the model claims. Pojun is built around the four problems that actually matter in authorized engagements:

| | Common approach | Pojun |
|---|---|---|
| Task completion | Model self-assessment / round budget exhausted | Goal + acceptance criteria + `goal_met` gate; unmet goals forced to "incomplete" |
| Vulnerability confirmation | Scanner output goes straight to the report | Evidence grading + mechanical verification + adversarial self-check; critical/high must be reproducible |
| Reporting | Concatenate findings into Markdown | Word-grade deliverable: goal achievement, traffic evidence, regression records, remediation roadmap |
| Long tasks | Context overflow → forget everything | Index / Summary / Raw three-layer context + compaction + value watchdog |
| Scope control | "Don't go out of scope" in the prompt | Task scope + write-back guard + native HTTP hard constraints |
| Egress | Unknown where traffic actually exits | Per-task egress receipt: role, capture, proxy pool, user agent |
| Cost | Single channel burns to rate limit | Multi-channel rotation + circuit breaker + role routing + budget gates |

> Pojun doesn't try to "one-click pwn everything." It aims to **prove what it can within authorized scope, downgrade what it can't prove, and honestly mark what's incomplete.**

Field-tested baseline (real authorized engagement, Kali deployment): 12 tasks, 56,000+ tool calls, **295 confirmed vulnerabilities** (28 critical / 140 high), 2,752 asset nodes — fully unattended.

---

## Quick Start

> Requires **PostgreSQL** (handled by install script / Compose); configure **LLM** in the UI
> (Anthropic / OpenAI / any compatible gateway, multi-channel rotation) after setup.

**Linux (Debian / Ubuntu / RHEL / Kali, root, fully automated interactive install):**

```bash
curl -fsSL https://github.com/chu0119/Pojun/releases/latest/download/install.sh | sudo bash
```

**macOS 13+ (Apple Silicon / Intel, one command, no sudo needed):**

```bash
curl -fsSL https://github.com/chu0119/Pojun/releases/latest/download/install.sh | bash
```

Automated: Homebrew detection → PostgreSQL 16 install + service → download & verify darwin package → generate config.json → register launchd service (auto-start + crash recovery) → health check.

**Windows / Docker (toolchain inside the image, zero host install):**

```bash
git clone --depth 1 https://github.com/chu0119/Pojun.git pojun && cd pojun
cp .env.example .env    # At minimum set POSTGRES_PASSWORD
docker compose up -d    # Linux; see repo for Windows/macOS overrides
# → http://127.0.0.1:8787
```

**After install (3-minute setup):**

1. Open `http://127.0.0.1:8787` → set admin password (≥8 chars)
2. Configure LLM channels in "Models" (≥2 channels + rotation = recommended)
3. Install tools in "Host Environment" as needed
4. Create a task with a one-line objective

---

## Interface

> All screenshots use `NEXT_PUBLIC_MOCK=1` **synthetic demo data**: domains use RFC
> reserved ranges, IPs use TEST-NET/private ranges, companies/personnel/credentials/vulnerabilities/traffic
> are all fictional. Screenshots demonstrate UI and information structure only.

| Dashboard: tasks / findings / assets / traffic / tokens at a glance | Task list: status, goal progress, finding distribution |
| :---: | :---: |
| ![Dashboard](screenshots/en/pojun-dashboard.png) | ![Tasks](screenshots/en/pojun-tasks.png) |

| Findings: severity stats, task attribution, retest/deepen entry | Settings: global runtime switches, language, security |
| :---: | :---: |
| ![Findings](screenshots/en/pojun-findings.png) | ![Settings](screenshots/en/pojun-settings.png) |

| Traffic: all HTTP(S) exchanges stored per-request | Logs: structured system + agent logs |
| :---: | :---: |
| ![Traffic](screenshots/en/pojun-traffic.png) | ![Logs](screenshots/en/pojun-logs.png) |

---

## Core Capabilities

| # | Capability | Summary |
|---|---|---|
| 1 | Multi-agent autonomous execution | Planner dispatches intents, workers execute CAS-claimed items, main agent handles conversation |
| 2 | Goal gate | Each goal has verifiable criteria; unmet goals block closure |
| 3 | Dual-graph architecture | Global asset graph × per-task exploration graph, stitched by anchors, lineage traceable |
| 4 | Evidence grading & deterministic regression | L1–L4 evidence, 4-class traffic binding, replayable finding regression specs |
| 5 | Native execution surface | Native HTTP, session reuse, background jobs, task-level scripts, PoC scaffolding |
| 6 | Context economy | Index ≤3KB / Summary ≤12KB / Raw on-demand; discipline fields never compacted |
| 7 | Cost & model governance | Multi-channel rotation, circuit breaker, role routing, budget gates, quota visibility |
| 8 | Scope & egress | Program Profile native HTTP constraints + per-task egress receipt |
| 9 | Vulnerability intelligence | NVD/KEV/GHSA/PoC time streams, 30-min high-severity fast lane |
| 10 | Red team & post-exploitation | Callback listener, native C2 + Payload Lab, 6-phase methodology, 92 tools |
| 11 | Quality engineering | 20 evaluation scenarios, A/B comparison, MCP health, OpenTelemetry, activity replay |
| 12 | Delivery | Word / Markdown / per-finding docx; goal achievement & evidence chain |
| 13 | Multi-attack-surface | Mini-programs, APK, source code, JS, AI/LLM, cloud/K8s, AD, middleware, wireless, smart contracts |
| 14 | Egress infrastructure | Proxy pool, Clash subscription, SSH pivot, C2 (3 forms), per-task egress receipt |
| 15 | Scheduling resilience | Peak-valley auto-pause, crash recovery, timeout restart with zero context loss |
| 16 | i18n | Chinese, English, Russian, Japanese, Korean; install-time selection, persistent across updates |

---

## Architecture

```mermaid
flowchart LR
  subgraph EG["Exploration Graph (per task)"]
    direction TB
    G["Goal"] -->|spawns| I1["Intent A"]
    I1 -->|yields| F["Fact"]
    F -->|derived_from| I2["Intent B"]
    I2 -->|yields| FD["Finding"]
  end
  subgraph AG["Asset Graph (global truth)"]
    direction TB
    RD["Root Domain"] --> SD["Subdomain"] --> SV["Service"] --> EP["Endpoint"]
  end
  I1 -.->|anchor| SD
```

**Go monolith backend** (`cmd/pojun`): HTTP server + engine scheduler + MITM proxy + tool execution.
**Next.js frontend** (`web/`): static export, embedded via `go:embed`, serves from the same binary.
**PostgreSQL**: sole persistent store; dual-graph (asset × exploration) with anchor stitching.

<details>
<summary>Directory structure</summary>

```
cmd/             pojun (main) / pojun-hostd (privilege helper) / pojun-maint (maintenance)
server/          HTTP handlers + engine scheduler + MITM + tool execution
agent/           Multi-agent layer (planner/worker/mainagent prompts & tools)
db/              PostgreSQL schema + stores (dual-graph, evidence, settings)
traffic/         MITM recording proxy + traffic index + evidence
intercept/       Three-layer intercept rules (regex + LLM judge + approval)
listener/        Callback receiver; guard/ approval gate
i18n/            Message catalog: zh-CN / en / ru / ja / ko
resource/        Capacity detection + adaptive resource planning
selfupdate/      One-click self-update: query Release → verify → swap
skills/          Built-in skills: vuln-hunting / redteam-ops / api-recon / …
web/             Next.js frontend (static export → go:embed)
docs/            Design documents / deployment guide / capability comparison
```

</details>

---

## Security & Compliance

**This tool is for personal learning, code research, and local technical verification only.**
It must not be used to test any online system or website. Permitted: reading source code,
verification in isolated local environments. Prohibited: scanning/probing/exploiting any
online system (regardless of authorization), actual penetration engagements, production use,
unauthorized access, or data theft.

Users must comply with all applicable laws and regulations in their jurisdiction.
**All legal responsibility arising from use of this tool rests solely with the user.**

This project is provided "as is" without warranty. Downloading, installing, or using it
constitutes acceptance of the above terms.

---

## Contributing

Issues and PRs welcome: bug fixes / documentation directly; new features — open an Issue
first to discuss scope and boundaries.

---

## License

**AGPL-3.0** — derivative works (including network services) must be similarly open-sourced.
Full terms in [LICENSE](LICENSE).

---

<div align="center">

**Pojun** — Find the crack in the perimeter, and prove it.

</div>
