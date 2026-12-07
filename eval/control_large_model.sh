#!/usr/bin/env bash
# Off-hours large-model control for 03 (T8 follow-up).
#
# Purpose: prove or disprove that the ~0.1 correctness on tiny models is a
# *prompt/pipeline* problem rather than a model-capability floor. Run the SAME
# task set and the SAME prompt through a much larger model; if correctness
# jumps, the pipeline is fine and the tiny models are the limit. If it does
# not, the prompt/schema/scorer is wrong.
#
# Heavy: a 8B model on this CPU bench saturates all cores for a long time, so
# run it outside working hours (the owner asked for exactly this).
#
# Usage: eval/control_large_model.sh [model] [prompt]
#   model   Ollama model tag (default qwen3:8b, already local)
#   prompt  v1|v2 (default v2 — the extract-don't-copy prompt)
#
# Writes reports/03-model-harness/predictions-control-<model>.jsonl + score.
set -euo pipefail

MODEL="${1:-qwen3:8b}"
PROMPT="${2:-v2}"
BASE="${ELCI_OLLAMA_URL:-http://127.0.0.1:11434}"
REF="${ELCI_REFERENCE_DATE:-2026-12-06}"
SLUG="${MODEL//[:\/]/-}"
OUT="reports/03-model-harness/predictions-control-${SLUG}-${PROMPT}.jsonl"
SCORE="reports/03-model-harness/score-control-${SLUG}-${PROMPT}.md"

# The 8B tier is slow on CPU; cap per-request time so one hung generation does
# not stall the whole control run, and take a bounded sample (--limit) unless
# ELCI_CONTROL_FULL=1. A sample is enough to separate "pipeline broken" from
# "model too small".
LIMIT="${ELCI_CONTROL_LIMIT:-20}"
limit_args=()
if [ "${ELCI_CONTROL_FULL:-0}" != "1" ]; then
  limit_args=(--limit "$LIMIT")
fi

echo "control: model=$MODEL prompt=$PROMPT limit=${LIMIT} (full=${ELCI_CONTROL_FULL:-0})"
python3 eval/run_tasks.py \
  --tasks eval/tasks.seed.jsonl \
  --target "$BASE" --model "$MODEL" --prompt "$PROMPT" \
  --reference-date "$REF" --whitelist eval/whitelist.json \
  "${limit_args[@]}" --out "$OUT"

python3 eval/score_tasks.py \
  --tasks eval/tasks.seed.jsonl --predictions "$OUT" \
  --whitelist eval/whitelist.json --thresholds eval/thresholds.gate2.json \
  --out "$SCORE"

echo "wrote $OUT and $SCORE"
echo "Compare its correctness against the tiny-model table in"
echo "specs/03-model-harness/design.md (OD-08): a large jump means the pipeline"
echo "is sound and the tiny models are the floor; no jump means the prompt or"
echo "scorer is the problem."
