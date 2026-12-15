# ARTEX Docker Setup Guide

Step-by-step guide to build, configure, and run **ARTEX** in Docker on Linux (`amd64` / `arm64`).

This guide covers the **Production Single-Port Stack** (`docker-compose.yml`, serving both the embedded Web UI and Go API on `http://localhost:8787`), followed by first-time login, LLM configuration, optional development/lab mode, and troubleshooting.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Docker Stack Overview](#docker-stack-overview)
- [Step-by-Step Setup (Production Single-Port Mode)](#step-by-step-setup-production-single-port-mode)
- [First-Time Setup & LLM Configuration](#first-time-setup--llm-configuration)
- [Optional: Development & Local Lab Mode](#optional-development--local-lab-mode)
- [Day-to-Day Docker Commands](#day-to-day-docker-commands)
- [Troubleshooting](#troubleshooting)

---

## Prerequisites

Verify these tools are installed before starting:

```bash
docker --version          # Docker Engine (v24+ recommended)
docker compose version    # Docker Compose v2 plugin
python3 --version         # Used by scripts/dev-init.sh to generate random hex secrets
ls -l /dev/net/tun        # Required on Linux for artex-gateway TUN mode
```

You also need at least one **LLM provider** for the agent engine to run tasks:
- **Cloud API key (recommended for 8 GiB RAM laptops / machines without a dedicated GPU)**: NVIDIA Build/NIM, Google Gemini, OpenAI, or Anthropic Claude.
- **Local Ollama**: Runs offline via Docker (`--profile local-llm`) or host Ollama; requires enough RAM/VRAM for your chosen model.

> **Usage Scope**: Per [README_EN.md](README_EN.md), ARTEX is intended for isolated local labs, authorized learning, and code research. Do not scan or test unauthorized live systems.

---

## Docker Stack Overview

`docker-compose.yml` runs four persistent services and spawns ephemeral non-root sandbox containers on demand:

| Service / Image | Image Tag (Local Build) | Purpose | Ports / Network |
| --- | --- | --- | --- |
| `postgres` | `postgres:16-alpine` | Primary PostgreSQL database (`pgdata` volume) | Internal `5432` (`artex-internal`) |
| `docker-socket-proxy` | `artex:local` (`docker-proxy`) | Authenticated Docker API policy proxy for sandbox containers | Internal `2375` (`artex-internal`) |
| `artex` | `artex:local` | Control plane, embedded Next.js static UI, REST/SSE API, and MITM recording proxy | Host `8787` (UI + API), `8788` (Proxy) |
| `artex-gateway` | `artex-gateway:local` | Transparent TUN/gVisor netstack gateway capturing sandbox TCP/UDP/DNS traffic | Host network (`NET_ADMIN`, `/dev/net/tun`) |
| Ephemeral sandboxes | `artex-sandbox:polyglot` | Non-root (`UID 1000`) execution containers (Python 3.12, Node.js 22, TypeScript, Playwright + Chromium, Ruby, PHP, Lua, `nmap`, `socat`, etc.) | `artex-sandbox` (`172.30.0.0/16`, `enable_icc=false`) |

Persistent host paths mounted into `artex`:
- `./data` → `/app/data` (task workspaces, sessions, traffic blobs, CA certificates, SQLite indexes)
- `./skills` → `/app/skills` (agent skills directory)

---

## Step-by-Step Setup (Production Single-Port Mode)

Building locally from `Dockerfile`, `Dockerfile.gateway`, and `Dockerfile.sandbox` ensures your containers include this repository's multi-provider LLM presets, UI localizations (`en`, `fil`, `zh-CN`), and polyglot sandbox toolchain.

### Step 1: Enter the Project Directory

```bash
cd /path/to/Artex-1.0.0.0-amd64-and-x64
```

### Step 2: Initialize `.env` and `./data` Directories

Run the initialization script to create `./data/tasks`, `./data/sessions`, `./data/ephemeral`, and `./data/ollama`, set non-root write permissions, and generate `.env` with secure random tokens (`POSTGRES_PASSWORD`, `ARTEX_GATEWAY_TOKEN`, and `ARTEX_DOCKER_PROXY_TOKEN`) plus an absolute `ARTEX_HOST_DATA_DIR`:

```bash
chmod +x scripts/dev-init.sh
./scripts/dev-init.sh
```

> If you prefer creating `.env` manually instead of using `scripts/dev-init.sh`, copy `.env.example` to `.env` and populate `POSTGRES_PASSWORD`, `ARTEX_HOST_DATA_DIR=$(pwd)/data`, `ARTEX_GATEWAY_TOKEN`, and `ARTEX_DOCKER_PROXY_TOKEN`.

Next, review and update `.env` for **Production Single-Port Mode**:

```env
# Pin Compose project name so volumes (artex_pgdata) stay consistent regardless of folder name
COMPOSE_PROJECT_NAME=artex
TZ=Asia/Manila

# Use locally built production images
ARTEX_IMAGE=artex
ARTEX_TAG=local
ARTEX_GATEWAY_IMAGE=artex-gateway
ARTEX_SANDBOX_IMAGE=artex-sandbox:polyglot

# Match docker-compose.yml transparent TUN gateway and standard human-in-the-loop approvals
ARTEX_SANDBOX_TRANSPARENT=true
ARTEX_AUTONOMOUS_LAB_MODE=false
ARTEX_LLM_STRICT_NO_FALLBACK=true

# Leave OLLAMA_BASE_URL empty if using Cloud LLM API keys (avoids seeding an unreachable local Ollama profile)
OLLAMA_BASE_URL=
```

Adjust memory limits in `.env` if you are on a low-RAM machine (for example, an 8 GiB RAM host):

```env
ARTEX_MEMORY_LIMIT=2g
ARTEX_PIDS_LIMIT=512
ARTEX_TOOL_MEMORY_LIMIT_MB=1536
ARTEX_SANDBOX_MEMORY_MB=1536
ARTEX_SANDBOX_CPUS=2
```

### Step 3: Build the Polyglot Sandbox Image

Build `artex-sandbox:polyglot` from `Dockerfile.sandbox` (installs Python, Node.js/TypeScript, Playwright + Chromium, Ruby, PHP, Lua, and network utilities under non-root `UID 1000`):

```bash
docker build -f Dockerfile.sandbox -t artex-sandbox:polyglot .
```

*(Equivalent shortcut: `make build-sandbox`)*

### Step 4: Build the Production Application and Gateway Images

Build `artex:local` (3-stage build: Next.js static export with `NEXT_PUBLIC_MOCK=0` → Go binary with `-tags embedui` → minimal Debian Bookworm runtime) and `artex-gateway:local`:

```bash
docker compose -f docker-compose.yml build
```

> First-time builds download Node.js and Go dependencies and compile the static UI; expect several minutes depending on your network speed.

### Step 5: Start the Production Stack

Launch all four services in detached mode (`restart: unless-stopped` keeps them running across reboots):

```bash
docker compose -f docker-compose.yml up -d --remove-orphans
```

### Step 6: (Optional) Apply Host Sandbox Firewall Isolation

`artex-gateway` automatically applies TUN routing and blocks the `artex-internal` subnet from inside its container. On Linux hosts where you want additional host-level `iptables` rules explicitly blocking sandbox access to `:8787` and cloud metadata (`169.254.169.254`), run:

```bash
sudo ARTEX_SANDBOX_TRANSPARENT=true ./scripts/artex-sandbox-firewall.sh
```

To remove those host rules later:

```bash
sudo ./scripts/artex-sandbox-firewall.sh --cleanup
```

### Step 7: Verify the Deployment

Check that all four containers are up and healthy:

```bash
docker compose -f docker-compose.yml ps
```

Verify the API health check, initial auth status, and embedded Web UI (use `--noproxy '*'` so system HTTP proxies do not intercept `127.0.0.1`):

```bash
curl --noproxy '*' -fsS http://127.0.0.1:8787/api/health
# Expected: {"ok":true}

curl --noproxy '*' -fsS http://127.0.0.1:8787/api/auth/status
# Expected before first login: {"initialized":false}

curl --noproxy '*' -fsS -I http://127.0.0.1:8787/
# Expected: HTTP/1.1 200 OK (Content-Type: text/html; charset=utf-8)
```

Check startup logs for `artex` and `artex-gateway`:

```bash
docker compose -f docker-compose.yml logs --tail=40 artex artex-gateway docker-socket-proxy
```

Confirm:
- `docker-socket-proxy` logs `listening on :2375`
- `artex` logs `listening on :8787 (data=/app/data, ...)` and `sandbox mode=docker image=artex-sandbox:polyglot`
- `artex-gateway` logs `mode=tun ... tun=artex-tun0` and `TUN + gVisor netstack routing active`

---

## First-Time Setup & LLM Configuration

### 1. Create the Administrator Account

1. Open **http://localhost:8787** in your browser.
2. On first launch, ARTEX redirects to **http://localhost:8787/setup**.
3. Create your administrator password and sign in.
4. Use the language selector in the top navbar to switch between **English (`en`)**, **Filipino (`fil`)**, and **Simplified Chinese (`zh-CN`)**.

### 2. Configure an LLM Provider

Until an LLM profile is configured, `artex` logs `no LLM provider configured — engine idle`. You can configure your provider in either of two ways:

#### Option A: Via the Web UI (Recommended)

1. Open **http://localhost:8787/system/llm** (**System → LLM Configuration**).
2. Pick a provider preset (**NVIDIA Build / NIM**, **Google Gemini**, **OpenAI**, **Anthropic Claude**, or **Ollama**).
3. Paste your API key (and base URL / model if customized) and click **Save**.
4. Click **Verify Tool-Call** to run a live `probe_tool_ready` structured tool-calling check (`POST /api/llm/verify`).

#### Option B: Via `.env` Environment Variables

Add credentials for one of the supported providers in `.env`, then recreate the `artex` container (`docker compose -f docker-compose.yml up -d artex`):

| Provider | Required Key Variable | Optional Model / Endpoint Variables |
| --- | --- | --- |
| NVIDIA Build / NIM | `NVIDIA_API_KEY` | `NVIDIA_BASE_URL` (default `https://integrate.api.nvidia.com/v1`), `NVIDIA_MODEL` (default `qwen/qwen2.5-coder-32b-instruct`) |
| Google Gemini | `GEMINI_API_KEY` | `ARTEX_LLM_MODEL` |
| OpenAI | `OPENAI_API_KEY` | `ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL` |
| Anthropic Claude | `ANTHROPIC_API_KEY` | `ARTEX_LLM_MODEL` |
| Ollama (Local/Remote) | `OLLAMA_BASE_URL` | `OLLAMA_MODEL` (default `qwen2.5-coder:7b`), `OLLAMA_API_KEY` (default `ollama`) |

Optional override: set `ARTEX_LLM_PROVIDER` to one of `nvidia`, `ollama`, `anthropic`, `openai`, `openai-responses`, or `gemini`.

---

## Optional: Development & Local Lab Mode

If you want live code hot-reload (Go `air` + Next.js dev server on `:5173`) or the bundled local OWASP Juice Shop lab target (`:3000`), use `Makefile` with `docker-compose.dev.yml`:

```bash
make dev         # Dev UI http://localhost:5173 + API http://localhost:8787
make dev-lab     # Dev stack + isolated OWASP Juice Shop (http://lab-juice-shop:3000 / 127.0.0.1:3000)
make dev-ollama  # Dev stack + local Docker Ollama (127.0.0.1:11434) + Juice Shop lab
```

> **Switching between Dev and Production**: Always run `down` on the active Compose file first so `artex-sandbox` bridge options (`enable_icc`) do not conflict:
> ```bash
> # Switching from Dev to Production:
> docker compose -f docker-compose.dev.yml --profile lab --profile local-llm --profile gateway down --remove-orphans
> docker compose -f docker-compose.yml up -d --remove-orphans
> ```

---

## Day-to-Day Docker Commands

Run these from the project root directory:

```bash
# Show service status
docker compose -f docker-compose.yml ps

# Check live CPU & RAM usage
docker stats --no-stream

# Follow application logs
docker compose -f docker-compose.yml logs -f artex

# Apply .env edits (recreates containers with updated environment variables)
docker compose -f docker-compose.yml up -d --remove-orphans

# Rebuild and restart after pulling or editing source code
docker compose -f docker-compose.yml build
docker compose -f docker-compose.yml up -d --remove-orphans

# Stop services (preserves PostgreSQL data volume and ./data)
docker compose -f docker-compose.yml stop

# Start previously stopped services
docker compose -f docker-compose.yml start

# Stop and remove containers + networks (preserves pgdata volume and ./data)
docker compose -f docker-compose.yml down --remove-orphans

# Reset a forgotten administrator password
./reset-password.sh
```

---

## Troubleshooting

### 1. Compose Error: `POSTGRES_PASSWORD`, `ARTEX_HOST_DATA_DIR`, or `ARTEX_DOCKER_PROXY_TOKEN` is required
`docker-compose.yml` enforces these variables with `:?` guards. Run `./scripts/dev-init.sh` (or populate them manually in `.env`) and retry `docker compose -f docker-compose.yml up -d`.

### 2. `curl http://127.0.0.1:8787/api/health` returns `400 Bad Request: Direct IP access is not allowed`
Your shell has `HTTP_PROXY` / `HTTPS_PROXY` set and the proxy is intercepting localhost requests. Bypass the proxy for local checks:

```bash
curl --noproxy '*' -fsS http://127.0.0.1:8787/api/health
```

### 3. `artex-sandbox` Network Conflict When Switching From Dev to Production
`docker-compose.dev.yml` sets `com.docker.network.bridge.enable_icc: "true"`, while `docker-compose.yml` sets `"false"`. Stop any managed sandbox containers and tear down the dev stack first:

```bash
docker ps -aq --filter "label=artex.sandbox.managed=true" | xargs -r docker rm -f
docker compose -f docker-compose.dev.yml --profile lab --profile local-llm --profile gateway down --remove-orphans
docker compose -f docker-compose.yml up -d --remove-orphans
```

### 4. `artex-gateway` Logs `open TUN failed ... falling back to iptables REDIRECT mode`
`/dev/net/tun` is missing or the Linux `tun` kernel module is not loaded. Load the module on the host (`sudo modprobe tun`) and restart `artex-gateway`:

```bash
docker compose -f docker-compose.yml restart artex-gateway
```

### 5. `artex` Logs `no LLM provider configured — engine idle`
No API key or active LLM profile exists yet. Open **http://localhost:8787/system/llm**, configure a provider, and run **Verify Tool-Call**.

### 6. Sandbox Container Cannot Write to Task/Session Workspace
Sandbox containers run as non-root `UID 1000`. Fix directory permissions on `./data`:

```bash
mkdir -p ./data/tasks ./data/sessions ./data/ephemeral
find ./data/tasks ./data/sessions ./data/ephemeral ! -type l -type d -exec chmod 0777 {} +
find ./data/tasks ./data/sessions ./data/ephemeral ! -type l -type f -exec chmod a+rw {} +
```

### 7. Port `8787` or `8788` Already in Use
Check which process or container owns the port and stop any conflicting dev or standalone container before starting the production stack:

```bash
docker ps --format "table {{.Names}}\t{{.Ports}}"
ss -tulpn | grep -E ':(8787|8788)\b'
```
