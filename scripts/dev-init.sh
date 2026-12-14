#!/usr/bin/env bash
# Initialize .env and required persistent directories for ARTEX Docker Development.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

mkdir -p ./data/tasks ./data/sessions ./data/ephemeral ./data/ollama
chmod -R 0777 ./data/tasks ./data/sessions ./data/ephemeral 2>/dev/null || true

rand_hex() {
  python3 -c "import secrets; print(secrets.token_hex($1))"
}

if [ ! -f .env ]; then
  PG_PASS="$(rand_hex 16)"
  PROXY_TOK="$(rand_hex 24)"
  GW_TOK="$(rand_hex 24)"
  cat > .env <<EOF
# ARTEX Docker Full-Stack Development Configuration
TZ=Asia/Manila
ARTEX_IMAGE=artex
ARTEX_TAG=local
ARTEX_GATEWAY_IMAGE=artex-gateway

# PostgreSQL
POSTGRES_USER=artex
POSTGRES_PASSWORD=${PG_PASS}
POSTGRES_DB=artex

# ============================================================================
# Multi-Provider AI Configuration (Editable here OR live in UI at /system/llm)
# Supports: nvidia | ollama | anthropic | openai | openai-responses | gemini
# ============================================================================
ARTEX_LLM_PROVIDER=
ARTEX_LLM_MODEL=
ARTEX_LLM_BASE_URL=
ARTEX_LLM_PROXY=

# 1) NVIDIA Build / NIM (https://build.nvidia.com/settings/api-keys -> nvapi-...)
NVIDIA_API_KEY=
NVIDIA_BASE_URL=https://integrate.api.nvidia.com/v1
NVIDIA_MODEL=qwen/qwen2.5-coder-32b-instruct

# 2) Ollama (Local Docker container http://ollama:11434/v1 or Host http://host.docker.internal:11434/v1)
OLLAMA_BASE_URL=http://ollama:11434/v1
OLLAMA_API_KEY=ollama
OLLAMA_MODEL=qwen2.5-coder:7b

# 3) Claude (Anthropic)
ANTHROPIC_API_KEY=

# 4) GPT (OpenAI)
OPENAI_API_KEY=

# 5) Gemini (Google)
GEMINI_API_KEY=

# ============================================================================
# Strict No-Fallback & Autonomous Lab Mode
# ============================================================================
# Never use mock responses and never silently rotate to fallback LLM profiles
ARTEX_LLM_STRICT_NO_FALLBACK=true
# Bypass secondary LLM fallback safety judge inside isolated local Docker labs
ARTEX_AUTONOMOUS_LAB_MODE=true

# ============================================================================
# Polyglot Sandbox & Host Memory Tuning (7.5 GiB RAM Linux Host)
# ============================================================================
ARTEX_MEMORY_LIMIT=2g
ARTEX_PIDS_LIMIT=512
ARTEX_TOOL_MEMORY_LIMIT_MB=1536
ARTEX_TOOL_TIMEOUT_S=120
ARTEX_TOOL_PIDS_LIMIT=256

ARTEX_SANDBOX_MODE=docker
ARTEX_SANDBOX_IMAGE=artex-sandbox:polyglot
ARTEX_SANDBOX_NETWORK=artex-sandbox
ARTEX_HOST_DATA_DIR=${ROOT_DIR}/data
ARTEX_SANDBOX_MEMORY_MB=1536
ARTEX_SANDBOX_CPUS=2
ARTEX_SANDBOX_PIDS_LIMIT=256
ARTEX_SANDBOX_SHM_MB=512
ARTEX_SANDBOX_AUTO_STOP=true
ARTEX_SANDBOX_SESSION_IDLE_MIN=20
ARTEX_SANDBOX_ALLOW_NET_RAW=true
ARTEX_PROXY_BLOCK_PRIVATE=false
ARTEX_SANDBOX_TRANSPARENT=false
ARTEX_SANDBOX_ENABLE_ICC=true

ARTEX_GATEWAY_TOKEN=${GW_TOK}
ARTEX_DOCKER_PROXY_TOKEN=${PROXY_TOK}
EOF
  echo "[artex-init] Created .env with secure random tokens and ARTEX_HOST_DATA_DIR=${ROOT_DIR}/data"
else
  # Ensure ARTEX_HOST_DATA_DIR matches current workspace path
  if grep -q "^ARTEX_HOST_DATA_DIR=" .env; then
    sed -i "s|^ARTEX_HOST_DATA_DIR=.*|ARTEX_HOST_DATA_DIR=${ROOT_DIR}/data|" .env
  else
    echo "ARTEX_HOST_DATA_DIR=${ROOT_DIR}/data" >> .env
  fi
  echo "[artex-init] Existing .env preserved and ARTEX_HOST_DATA_DIR verified (${ROOT_DIR}/data)"
fi
