#!/usr/bin/env bash
# Start a resident llama-server for a model from eval/models.json (R10).
#
# Usage: eval/serve.sh <model-name> <path-to-gguf> [port]
#
# Behaviour (design.md "Server helper" + "Determinism"):
#   - health-wait: GET /health returns 503 while loading (llama.cpp behavior),
#     200 when ready; the wait budget is ELCI_HEALTH_TIMEOUT seconds.
#   - keep-model-loaded: no idle unload flag is passed, so the model stays
#     resident for the whole run (cold start is measured once, warm TTFT after).
#   - prompt cache stays on (llama-server default) unless ELCI_NO_CACHE=1.
#   - RAM-guard: refuse a model larger than ELCI_RAM_BUDGET_FRACTION of
#     MemAvailable — 16 GB laptops share RAM with everything else.
#   - version capture: `llama-server --version` is written to the file named by
#     ELCI_SERVER_VERSION_FILE (default: alongside this script) so every run can
#     record the exact binary that produced its numbers.
#   - the server PID is echoed in a machine-readable line for run_tasks.py
#     --server-pid (RSS capture, R8).
set -euo pipefail

MODEL="${1:?usage: serve.sh <model-name> <gguf-path> [port]}"
WEIGHTS="${2:?usage: serve.sh <model-name> <gguf-path> [port]}"
PORT="${3:-8081}"
BUDGET_FRACTION="${ELCI_RAM_BUDGET_FRACTION:-0.5}"
HEALTH_TIMEOUT="${ELCI_HEALTH_TIMEOUT:-120}"
VERSION_FILE="${ELCI_SERVER_VERSION_FILE:-$(dirname "$0")/llama-server.version.txt}"
# Pinned context (R10). llama-server otherwise defaults to the model's trained
# context (262144 for Qwen3.5) and allocates a KV cache for it — measured at
# ~4.5 GB RSS for a 532 MB Q4 model, blowing the 2.5 GB Gate-2 budget for no
# benefit: the parser prompt is < 400 tokens. 4096 is ample and matches
# Ollama's own default here.
CTX="${ELCI_SERVER_CTX:-4096}"

size=$(stat -c %s "$WEIGHTS")
free_kb=$(awk '/MemAvailable/{print $2}' /proc/meminfo)
budget_bytes=$(python3 -c "print(int(${free_kb}*1024*${BUDGET_FRACTION}))")
if [ "$size" -gt "$budget_bytes" ]; then
  echo "RAM-guard: $WEIGHTS ($size bytes) exceeds ${BUDGET_FRACTION}x MemAvailable — refusing to start" >&2
  exit 1
fi

llama-server --version >"$VERSION_FILE" 2>&1 || true
echo "server version:"
sed 's/^/  /' "$VERSION_FILE"

flags=(-m "$WEIGHTS" --host 127.0.0.1 --port "$PORT" -c "$CTX")
if [ "${ELCI_NO_CACHE:-0}" != "1" ]; then
  flags+=(--cache-prompt)   # explicit: prompt reuse on (llama-server default)
fi

echo "starting $MODEL on :$PORT (weights $size bytes)"
llama-server "${flags[@]}" >"$VERSION_FILE.log" 2>&1 &
server_pid=$!
echo "SERVER_PID=$server_pid"

# health-wait: /health returns 503 while loading (llama.cpp behavior)
for _ in $(seq 1 "$HEALTH_TIMEOUT"); do
  code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:${PORT}/health" || true)
  if [ "$code" = "200" ]; then
    echo "ready: http://127.0.0.1:${PORT} (pid $server_pid)"
    exit 0
  fi
  if ! kill -0 "$server_pid" 2>/dev/null; then
    echo "server exited during load — see $VERSION_FILE.log" >&2
    tail -n 40 "$VERSION_FILE.log" >&2 || true
    exit 1
  fi
  sleep 1
done
echo "timeout waiting for health on :$PORT after ${HEALTH_TIMEOUT}s" >&2
kill "$server_pid" 2>/dev/null || true
exit 1
