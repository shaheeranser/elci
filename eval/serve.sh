#!/usr/bin/env bash
# Start a resident llama-server for a model from eval/models.json (R10).
# Usage: eval/serve.sh <model-name> <path-to-gguf> [port]
set -euo pipefail

MODEL="${1:?usage: serve.sh <model-name> <gguf-path> [port]}"
WEIGHTS="${2:?usage: serve.sh <model-name> <gguf-path> [port]}"
PORT="${3:-8081}"
BUDGET_FRACTION="${ELCI_RAM_BUDGET_FRACTION:-0.5}"

size=$(stat -c %s "$WEIGHTS")
free_kb=$(awk '/MemAvailable/{print $2}' /proc/meminfo)
budget_bytes=$(python3 -c "print(int(${free_kb}*1024*${BUDGET_FRACTION}))")
if [ "$size" -gt "$budget_bytes" ]; then
  echo "RAM-guard: $WEIGHTS ($size bytes) exceeds ${BUDGET_FRACTION}x MemAvailable — refusing to start" >&2
  exit 1
fi

echo "starting $MODEL on :$PORT (weights $size bytes)"
llama-server -m "$WEIGHTS" --host 127.0.0.1 --port "$PORT" &
server_pid=$!

# health-wait: /health returns 503 while loading (llama.cpp behavior)
for _ in $(seq 1 120); do
  code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:${PORT}/health" || true)
  if [ "$code" = "200" ]; then
    echo "ready: http://127.0.0.1:${PORT} (pid $server_pid)"
    exit 0
  fi
  sleep 1
done
echo "timeout waiting for health on :$PORT" >&2
kill "$server_pid" 2>/dev/null || true
exit 1
