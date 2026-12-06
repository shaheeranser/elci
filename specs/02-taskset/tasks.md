# Tasks — 02-taskset

- [x] T1 (R1): `eval/tasks.schema.json` — kinds, langs, expect shapes
      (search-parse filters / action key+value / refusal category). *(2026-12-06)*
- [x] T2 (R1,R2): `eval/whitelist.json` — the gsettings action whitelist
      (theme, dark-style, accent, wallpaper-ish read-only first pass; every
      action task must reference a listed key). *(2026-12-06)*
- [x] T3 (R3,R4,R5): `eval/tasks.seed.jsonl` — 23 seed tasks (en 14, ur 4,
      ur-Latn 5; search_parse 16, action 3, refusal 4), parse-checked.
      *(2026-12-06; full schema-validation check still pending — T4)*
- [ ] T4 (R2): full schema validation of the seed set (validate `expect`
      shapes per kind against tasks.schema.json, not just JSON-parse).
- [x] T5 (R6,R7,R8): `eval/score_tasks.py` — offline scorer: schema-validity,
      per-field correctness (normalized), refusal correctness, per-kind and
      overall tables, `--selftest` fixture, thresholds passed via file.
      *(2026-12-06; `--selftest` verified passing in the kickoff-session
      audit — `python3 eval/score_tasks.py --selftest` → `selftest PASSED`;
      the earlier threshold-assertion bug has been fixed.)*
- [x] T6 (R9): `eval/thresholds.gate2.json` — frozen Gate-2 thresholds
      (referenced by 03's design before any model run). *(2026-12-06)*
- [ ] T7: grow the seed set to 50–100 tasks (owner-authored additions
      preferred; agent drafts in `eval/tasks.draft.jsonl` for review).
- [ ] T8: baseline copy of research-repo `eval-set.jsonl` cross-references
      (q001–q008 map onto search_parse tasks) — document the mapping in
      `eval/README.md`.
