# Tasks — 04-orchestrator-core

Drafted round 1 (implementation gate: after 03's first real model run).

**State note (2026-12-09):** milestone 04 is active. Config, the rule router,
and deterministic output normalisation are implemented and exercised offline.
The runtime model client is wired and covered by stubbed HTTP tests. The daemon remains open. OD-09 is resolved. OD-10 awaits its implementation entry.

- [x] T1 (R1,R2): config load/save with precedence and atomic defaults.
- [x] T2 (R3,R4): rule-based intent router with search as the safe default.
- [ ] T3 (R5,R6): confirmed config aliases expand before parsing, and the
      interpreter reports matched terms. Correlating Kensaku-side expansions
      remains pending on the adapter probe.
- [ ] T4 (R7,R8): core executor verifies allowlisted settings, requires
      approval, and returns the exact command and result. Stubbed runner tests
      pass. CLI confirmation and audit display remain open under OD-10.
- [ ] T5 (R9): bounded NDJSON framing and private listener are in place.
      Foreground serve and attach CLI wiring are pending.
- [ ] T6 (R10): sidecar supervision (health probe, backoff restart, attach
      to system instance).
- [ ] T7: daemon integration tests with stub engine + stub model client.

- [x] T8 (R12): deterministic output normalisation with an offline replay of
      saved model outputs. See the design for the paired results.
- [ ] T9 (R11): choose and validate pre-parser Urdu/Roman-Urdu normalisation
      against the frozen tasks. Confirmed domain aliases are available from T3.
- [x] T10: wire the OpenAI-compatible runtime parser to the interpreter and
      configured endpoint, verified with stubbed HTTP responses. A live run
      remains part of 05's bench verification.
