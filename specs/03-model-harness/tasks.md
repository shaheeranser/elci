# Tasks — 03-model-harness

**State note (2026-12-06, audit):** the harness code exists and the stub
pipeline is verified end-to-end (run → score → threshold report). Everything
marked "unverified" below has never executed against a real model/server.

- [x] T1 (R6): `eval/models.json` — pinned registry (Qwen3.5-0.8B/2B, Gemma 4
      E2B; E4B optional; license + size + serving command per entry).
      *(2026-12-06)*
- [x] T2 (R10): `eval/serve.sh` — llama-server wrapper: health-wait (503 =
      loading), RAM-guard, keep-loaded flags, version capture.
      *(2026-12-06 written; 2026-12-07 hardened and RUN: version capture to
      file, explicit `--cache-prompt`, `SERVER_PID=` line for RSS, early-exit
      when the process dies during load, and a **pinned `-c 4096`** (R10 — the
      missing pin let llama-server allocate a 262144-token KV cache, 4470 MB
      RSS). Verified end-to-end against llama.cpp b13045 + the pinned Q4_K_M
      GGUF: health-wait reached 200, `. /props` shows `n_ctx: 4096`, RSS
      ~1.3 GB, full 57-task run scored.)*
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
      *(2026-12-07, two 57-task runs at reference-date 2026-12-06:
      **authoritative** = `llama-server` (llama.cpp b13045) + pinned
      `Qwen3.5-0.8B-Q4_K_M.gguf` → validity 0.947 PASS, correctness en 0.097 /
      ur 0.154 / ur-Latn 0.000 FAIL, TTFT p95 0.53 s PASS, RSS 1310 MB PASS
      (after pinning context, see below); **cross-check** = Ollama
      `qwen3.5:0.8b` (Q8_0) → validity 1.000, same correctness failure, so not
      a quant artefact. Report + predictions/score under
      `reports/03-model-harness/`. This run also exposed and fixed the
      unpinned-context bug: `serve.sh` now pins `-c 4096` (R10), else the KV
      cache for the 262144 trained context cost 4470 MB RSS.)*
- [x] T9: Urdu-block diagnostics. *(2026-12-07: trigger NOT met — T9 fires on
      ur **validity** < 50%, but ur validity is 100% on both runs. Urdu
      correctness is low (ur ~0.15, ur-Latn 0.00–0.08) from script leakage
      (Devanagari), transliteration drift, and semantic misses — the design
      classifies this as data, not a harness bug. Raw outputs preserved in the
      predictions files for the owner's analysis.)*
- [x] T10 (prompt iteration, design "to be iterated against the task set"):
      `run_tasks.py --prompt v1|v2` + `--limit`. v2 adds extract-don't-copy
      rules and worked examples. *(2026-12-07: v2 fixes the English echo
      failure — 10/10 English search tasks extract keywords instead of
      copying the request — but not Urdu-script echo or field precision.
      Also: the runner now flushes each prediction to disk so an interrupted
      real-model run is still scorable.)*
- [x] T11 (OD-07): endpoint style resolved OpenAI-compat; runner fallback
      moved to `json_object`. *(2026-12-07)*
- [ ] T12 (OD-08 evidence): model shortlist measured at 0.8B/1B/1.5B/1.7B/2B;
      large-model (8B) control scheduled off-hours via
      `eval/control_large_model.sh` to separate model-capability floor from
      pipeline/prompt defect. Blocked on OD-12 for a final read.
- [x] T13 (OD-12): "make the harness less strict" — implemented
      `score_tasks.py::text_matches`: exact OR subset OR Jaccard≥0.5 over
      stop-word-filtered content tokens, with a full-input-echo veto;
      selftest covers all four branches incl. the echo trap. All recorded runs
      re-scored (design.md §OD-12). *(2026-12-07, owner-directed.)*
- [ ] T14 (02 follow-up): the 4 labels that require alias/transliteration
      expansion (t002/t013/t016/t042) are now tolerated, not fixed. The 02 task
      set should accept either form, or those tasks move to the alias milestone
      (04 R5). Not a 03 blocker.
