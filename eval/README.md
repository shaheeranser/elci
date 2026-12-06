# Eval — Elçi copilot task set

- `tasks.schema.json` — the task contract (three kinds: search_parse / action / refusal).
- `tasks.seed.jsonl` — 23 seed tasks (en ×14 incl. action/refusal, ur ×4, ur-Latn ×5).
- `whitelist.json` — the only keys an `action` task may reference.
- `run_tasks.py` — produce predictions (stub target = offline pipeline proof; HTTP target = llama-server with JSON-schema-constrained output).
- `score_tasks.py` — offline scorer (validity, per-field correctness, refusal correctness, thresholds) with `--selftest`.
- `thresholds.gate2.json` — FROZEN Gate-2 thresholds (research-repo DECISIONS Gate 2).
- `models.json` — pinned round-2 model registry (weights stay local-only).

Commands:

```sh
python3 eval/score_tasks.py --selftest
python3 eval/run_tasks.py --tasks eval/tasks.seed.jsonl --target stub \
  --reference-date 2026-12-06 --out reports/predictions-stub.jsonl
python3 eval/score_tasks.py --tasks eval/tasks.seed.jsonl \
  --predictions reports/predictions-stub.jsonl \
  --whitelist eval/whitelist.json --thresholds eval/thresholds.gate2.json
bash eval/serve.sh qwen3.5-0.8b /path/to/weights.gguf 8081
python3 eval/run_tasks.py --tasks eval/tasks.seed.jsonl \
  --target http://127.0.0.1:8081 --reference-date 2026-12-06 \
  --whitelist eval/whitelist.json --out reports/predictions-qwen08.jsonl
```

Task-file dates are resolved against an injected reference date
(`--reference-date`; default today). Seed expectations assume **2026-12-06** —
pass that date to reproduce the labelled results exactly.
