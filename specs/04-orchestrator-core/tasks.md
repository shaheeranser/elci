# Tasks — 04-orchestrator-core

Drafted round 1 (implementation gate: after 03's first real model run).

**State note (2026-12-06, kickoff session):** nothing here is implemented
yet. Design expanded with watcher/hijri-cli precedent detail (config
loader shape, socket discipline, supervision backoff) in the same session;
OD-09 and OD-10 remain open.

- [ ] T1 (R1,R2): config load/save with precedence + atomic defaults.
- [ ] T2 (R3,R4): rule-layer intent router with safe-default fallback.
- [ ] T3 (R5,R6): alias table (user-confirmed entries) + expansion logging.
- [ ] T4 (R7,R8): action executor — whitelist lookup, confirmation gate,
      audited output.
- [ ] T5 (R9): unix-socket control plane (serve + attach modes).
- [ ] T6 (R10): sidecar supervision (health probe, backoff restart, attach
      to system instance).
- [ ] T7: daemon integration tests with stub engine + stub model client.
