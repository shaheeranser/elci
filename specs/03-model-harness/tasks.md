# Tasks — 03-model-harness

**State note (2026-12-06, audit):** the harness code exists and the stub
pipeline is verified end-to-end (run → score → threshold report). Everything
marked "unverified" below has never executed against a real model/server.

- [x] T1 (R6): `eval/models.json` — pinned registry (Qwen3.5-0.8B/2B, Gemma 4
      E2B; E4B optional; license + size + serving command per entry).
      *(2026-12-06)*
- [x] T2 (R10): `eval/serve.sh` — llama-server wrapper: health-wait (503 =
      loading), RAM-guard, keep-loaded flags, version capture.
      *(2026-12-06 written; 2026-12-07 hardened: version capture to file,
      explicit `--cache-prompt`, `SERVER_PID=` line for RSS capture, early-exit
      when the process dies during load. Flag names verified against
      llama.cpp b13045 `--help`; the full start path is still unrun because
      no GGUF reached this bench in-session — see T8.)*
- [x] T3 (R1,R2): `eval/run_tasks.py` — task runner: `--target stub|<url>`,
      reference-date injection, predictions JSONL output with per-task
      latency. *(2026-12-06; stub path verified end-to-end. 2026-12-07: HTTP
      path additionally verified live — streaming SSE, `--model` for generic
      OpenAI-compat servers, non-SSE body fallback, TTFT, header metadata.)*
- [x] T4 (R3,R5): constrained-output request path — json_schema first, format
      fallback on 400, attempt budget 2, raw-output capture on failure.
      *(2026-12-06 written; 2026-12-07 CORRECTED and verified against a live
      qwen3.5:0.8b: the old union schema required a `kind` field the scorer
      rejects, so real output scored invalid — now per-kind schemas with no
      envelope key; 400 fallback is openai-compat `json_object` not
      Ollama-native `format`; thinking disabled via
      `reasoning_effort:none`. 57/57 schema-valid on the live run.)*
- [x] T5 (R2): stub-target self-run producing a predictions file the scorer
      accepts (pipeline proof without a model). *(2026-12-06; verified — 23
      predictions, scored)*
- [x] T6 (R8): report generator — per-model summary (validity, per-lang
      correctness, latency p50/p95) vs `thresholds.gate2.json` pass/fail.
      *(2026-12-06; threshold reporting lives in score_tasks.py and is
      selftest-verified. 2026-12-07: added latency/TTFT p50/p95, token totals,
      RSS and cold-start reporting, and gated `ttft_warm_max_s` /
      `rss_max_gb` / `cold_start_max_s` — previously only validity and
      correctness were checked.)*
- [x] T7 (R4): token-usage capture when the server reports it.
      *(2026-12-06 written; 2026-12-07 verified live — prompt/completion tokens
      captured and aggregated, 11119 + 3907 over 57 tasks.)*
- [x] T8: first REAL model run (Qwen3.5-0.8B) on the bench.
      *(2026-12-07: qwen3.5:0.8b (Q8_0 Ollama tag) via its OpenAI-compat endpoint,
      57 tasks, reference-date 2026-12-06. Result: schema-validity 1.000 PASS;
      correctness en 0.161 / ur 0.154 / ur-Latn 0.077 — all three FAIL.
      warm TTFT p95 2.39 s PASS; latency p50/p95 4742/9179 ms. Report +
      machine-readable predictions/score under `reports/03-model-harness/`.
      The dedicated llama-server path was NOT exercised (needs a local GGUF;
      the download did not finish in-session) — recorded as unverified.)*
- [x] T9: Urdu-block diagnostics. *(2026-12-07: trigger NOT met — T9 fires on
      ur **validity** < 50%, but ur validity is 100% (13/13). Urdu
      correctness is low (ur 0.154, ur-Latn 0.077) from script leakage
      (Devanagari), transliteration drift, and semantic misses — the design
      classifies this as data, not a harness bug. Raw outputs preserved in
      `predictions-qwen08.jsonl` for the owner's analysis.)*
