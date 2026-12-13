# Tasks — 04-orchestrator-core

Drafted round 1 (implementation gate: after 03's first real model run).

**State note (2026-12-09):** milestone 04 is active. Config, the rule router,
and deterministic output normalisation are implemented and exercised offline.
The runtime model client is wired and covered by stubbed HTTP tests.
The foreground daemon and attach client implement OD-09 and OD-10.
Sidecar supervision and stub-engine integration are verified offline.
The live protected-action check with a registered policy is verified
(2026-12-12).

- [x] T1 (R1,R2): config load/save with precedence and atomic defaults.
- [x] T2 (R3,R4): rule-based intent router with search as the safe default.
- [x] T3 (R5,R6): confirmed config aliases expand before parsing, and the
      interpreter reports matched terms. The 2026-12-09 probe proved Kensaku
      expands its side; a 2026-12-13 surface probe found the interpretation
      trace exists **only in the CLI path** (GET /search and the MCP search
      tool both omit it), which removes the assumed V3 dependency: the CLI is
      a trace-bearing path today. Orchestrator-side reporting landed
      2026-12-13 test-first: interpret responses carry `matched_aliases`,
      the CLI prints an `Aliases:` line, and `elci attach --alias-probe`
      records the double expansion — Elçi's matched aliases plus the
      engine's trace for the same canonical query — through
      `kensaku.NewCLITracer`, wired when `serve` gets `--kensaku-cli`.
      Live-verified on an isolated synthetic corpus (see
      `reports/04-orchestrator-core/t3-alias-probe-live-2026-12-13.json`,
      local); the approved CLI fixture baseline still passes. OD-04 (main
      transport) stays open and unaffected.
- [x] T4 (R7,R8): whitelist, routine terminal approval, protected OS
      authentication, and command/result display are wired. Approval flows
      are verified with a stub authenticator and command runner.
- [x] T5 (R9): bounded NDJSON control plane with foreground serve and attach,
      a private socket, and stale-socket recovery.
- [x] T6 (R10): on-demand state, attach-only default, and opt-in loopback
      Kensaku CLI supervision with isolated data and bounded restart backoff.
      Verified with fake process and wait functions. The live recovery is
      measured (2026-12-12): SIGKILL of a supervised `kensaku-cli serve`
      child on a fresh isolated instance is detected within one health tick
      and the engine is healthy again 1.04 s later; see
      `reports/04-orchestrator-core/r10-kensaku-recovery-2026-12-12.json`
      (local). The native socket remains V3 verification work.
- [x] T7: daemon integration covers stub-engine state, typed unavailability,
      daemon readiness during engine failure, and stub-parser interpretation.

- [x] T8 (R12): deterministic output normalisation with an offline replay of
      saved model outputs. See the design for the paired results.
- [x] T9 (R11): owner approved pure-Go input normalisation. Runtime rules
      and the frozen-eval input path are implemented test-first. The paired
      live run (2026-12-12, full 57-task set, Qwen3.5-0.8B Q8 and re-pulled
      Qwen3.5-2B, identical arms toggling only prepared inputs) measured
      **no aggregate Roman-Urdu lift and no English regression** at either
      tier; the 0.8B's t013/t042 text fields were fixed but no task flipped.
      The measured lever is the R12 output normaliser: on the same live 2B
      predictions it lifts overall 0.211→0.298 (en 0.258→0.355). See
      `reports/04-orchestrator-core/r11-paired-run-2026-12-12.json` (local).
- [x] T10: wire the OpenAI-compatible runtime parser to the interpreter and
      configured endpoint, verified with stubbed HTTP responses. A live run
      remains part of 05's bench verification.
- [x] T11 (R7, OD-10): live polkit checks are complete. The 2026-12-09 run
      proved the unregistered-policy refusal. The 2026-12-12 run installed the
      policy and verified the positive challenge (authenticated, stub runner
      invoked, command and output audited) and the cancelled challenge
      (declined, runner never invoked) on an active GNOME Wayland session.
- [x] T12 (R1/R7/R9): contract tests cover concurrent first-run config,
      protected approval bypass, and regular-file preservation at the socket
      path. The owner approved all five CLI captures on 2026-12-09. Their
      stable expectations are checked by the recorder. See
      [verification.md](verification.md) for the performance worklist.

## Handoff drill (2026-12-12, per specs/handoff.md §3)

Cloned the repository to a scratch directory and followed `HANDOFF.md` only.
The cold session reached a working state and could state, without asking:
active milestone `04-orchestrator-core`, the one unticked task (T3, blocked
on the V3 trace-bearing adapter), the open OD list (OD-04, OD-05, OD-08,
OD-11), and the eval commands. Build, vet, the Go test suite, both eval
selftests, and the seed validation all passed in the clone; the pre-commit
hooks installed via the documented `git config` line.

Caveat at drill time: local `main` was ahead of its `origin/main` reference,
so the drill cloned the local repository. The owner pushed `main` to origin
later the same day (`50340a9..0411a72`), so the public clone URL now
reproduces the current tree.
