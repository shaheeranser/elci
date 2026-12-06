# Tasks — 03-model-harness

**State note (2026-12-06, audit):** the harness code exists and the stub
pipeline is verified end-to-end (run → score → threshold report). Everything
marked "unverified" below has never executed against a real model/server.

- [x] T1 (R6): `eval/models.json` — pinned registry (Qwen3.5-0.8B/2B, Gemma 4
      E2B; E4B optional; license + size + serving command per entry).
      *(2026-12-06)*
- [x] T2 (R10): `eval/serve.sh` — llama-server wrapper: health-wait (503 =
      loading), RAM-guard, keep-loaded flags, version capture.
      *(2026-12-06; unverified — needs a real llama-server run)*
- [x] T3 (R1,R2): `eval/run_tasks.py` — task runner: `--target stub|<url>`,
      reference-date injection, predictions JSONL output with per-task
      latency. *(2026-12-06; stub path verified end-to-end)*
- [x] T4 (R3,R5): constrained-output request path — json_schema first, format
      fallback on 400, attempt budget 2, raw-output capture on failure.
      *(2026-12-06; written but UNVERIFIED — no real server contacted yet)*
- [x] T5 (R2): stub-target self-run producing a predictions file the scorer
      accepts (pipeline proof without a model). *(2026-12-06; verified — 23
      predictions, scored)*
- [x] T6 (R8): report generator — per-model summary (validity, per-lang
      correctness, latency p50/p95) vs `thresholds.gate2.json` pass/fail.
      *(2026-12-06; threshold reporting lives in score_tasks.py and is
      selftest-verified)*
- [x] T7 (R4): token-usage capture when the server reports it.
      *(2026-12-06; unverified — needs a real server)*
- [ ] T8: first REAL model run (Qwen3.5-0.8B) on the bench — needs a GGUF
      downloaded (local-only) + llama-server present; record results under
      `reports/03-model-harness/` and update HANDOFF state block.
- [ ] T9: Urdu-block diagnostics if ur validity < 50% on the first run
      (expected weak spot; data, not a bug).
