#!/usr/bin/env bash
# Helper CLI to verify or configure Multi-Provider AI (NVIDIA NIM / Ollama / Claude / GPT)
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

API_BASE="${ARTEX_API_BASE:-http://127.0.0.1:8787}"

usage() {
  cat <<EOF
Usage:
  ./scripts/setup-open-weights-llm.sh --verify
  ./scripts/setup-open-weights-llm.sh --pull-ollama [MODEL]
  ./scripts/setup-open-weights-llm.sh --set-nvidia <nvapi-key> [MODEL]

Examples:
  # Pull a compact open-weights tool-calling model into the Docker Ollama service:
  ./scripts/setup-open-weights-llm.sh --pull-ollama qwen2.5-coder:7b

  # Configure NVIDIA Build / NIM (https://build.nvidia.com/settings/api-keys) in .env:
  ./scripts/setup-open-weights-llm.sh --set-nvidia nvapi-xxxx qwen/qwen2.5-coder-32b-instruct
EOF
}

upsert_env() {
  local key="$1"
  local val="$2"
  [ -f .env ] || ./scripts/dev-init.sh
  if grep -q "^${key}=" .env; then
    sed -i "s|^${key}=.*|${key}=${val}|" .env
  else
    echo "${key}=${val}" >> .env
  fi
}

case "${1:-}" in
  --pull-ollama)
    MODEL="${2:-qwen2.5-coder:7b}"
    echo "[llm] Starting Docker Ollama service and pulling ${MODEL}..."
    docker compose -f docker-compose.dev.yml --profile local-llm up -d ollama
    docker compose -f docker-compose.dev.yml --profile local-llm exec ollama ollama pull "$MODEL"
    upsert_env "OLLAMA_MODEL" "$MODEL"
    echo "[llm] Pulled ${MODEL}. You can select or switch to Ollama anytime at http://localhost:5173/system/llm"
    ;;
  --set-nvidia)
    KEY="${2:?Missing nvapi-... key from https://build.nvidia.com/settings/api-keys}"
    MODEL="${3:-qwen/qwen2.5-coder-32b-instruct}"
    upsert_env "NVIDIA_API_KEY" "$KEY"
    upsert_env "NVIDIA_MODEL" "$MODEL"
    upsert_env "ARTEX_LLM_PROVIDER" "nvidia"
    echo "[llm] Updated .env with NVIDIA_API_KEY and model ${MODEL}. Restart artex-dev or update directly in UI (/system/llm)."
    ;;
  --verify)
    echo "[llm] Checking ARTEX backend health at ${API_BASE}/api/health ..."
    curl --noproxy '*' -fsS "${API_BASE}/api/health" && echo ""
    echo "[llm] Checking provider status via UI / API (use /system/llm -> Verify Tool-Call for authenticated profile verification)."
    ;;
  *)
    usage
    ;;
esac
