# Tasks — 04-orchestrator-core

Drafted round 1 (implementation gate: after 03's first real model run).

**State note (2026-12-09):** milestone 04 is active. Config loading and
atomic persistence are implemented and tested offline.

- [x] T1 (R1,R2): config load/save with precedence and atomic defaults.
- [ ] T2 (R3,R4): rule-layer intent router with safe-default fallback.
- [ ] T3 (R5,R6): alias table (user-confirmed entries) + expansion logging.
- [ ] T4 (R7,R8): action executor — whitelist lookup, confirmation gate,
      audited output.
- [ ] T5 (R9): unix-socket control plane (serve + attach modes).
- [ ] T6 (R10): sidecar supervision (health probe, backoff restart, attach
      to system instance).
- [ ] T7: daemon integration tests with stub engine + stub model client.

- [x] T8 (R12): deterministic parser output normalisation and offline replay.
      See the design for the paired results.
