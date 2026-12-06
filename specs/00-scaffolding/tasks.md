# Tasks — 00-scaffolding

Checklist. Each task cites the requirement IDs it satisfies. Tick as work
lands; add dated entries for new work.

**State note (2026-12-06, kickoff session):** T3–T8 and T10 landed and are
verified (build/vet/test green offline, gofmt clean, scorer selftest
passes, hooks reject bad subjects and private-register content
behaviourally). T9 (drill) runs after T12's initial commit — the drill
clones the repo, and a clone needs at least one commit. T11 (owner review)
closes the milestone. OD-01/02/03 resolved by the owner this session
(design.md).

- [x] T1 (R1): skeleton — AGENTS.md, HANDOFF.md, README.md, LICENSE (MIT),
      NOTICE.md (Kensaku MIT verbatim + model notes), .gitignore. *(2026-12-06)*
- [x] T2 (R1): governing specs — architecture.md, style-guide.md,
      agent-practices.md, handoff.md + all six milestone spec stubs.
      *(2026-12-06)*
- [x] T3 (R2): `go.mod` (`github.com/shaheeranser/elci`, Go 1.22) + zero
      dependencies. *(2026-12-06, kickoff)*
- [x] T4 (R2,R4): `cmd/elci` minimal entry — stdlib flag + verbs-map
      dispatch per OD-01; `elci ask` stub and `elci version` wired;
      compiles, runs offline. *(2026-12-06, kickoff)*
- [x] T5 (R1): engine interface package (`internal/engine`) with the five
      surfaces, typed errors + `InterfaceVersion`, and stub engine
      (committed synthetic fixtures, deterministic name>content ranking,
      filter-honoring, OverBudget simulation). *(2026-12-06, kickoff)*
- [x] T6 (R2,R4): tests — engine contract test through the five surfaces
      (external test package) + version cmd test; offline. *(2026-12-06,
      kickoff)*
- [x] T7 (R5,R6): `scripts/hooks/commit-msg` (R5 subject regex + R6
      trailer refusal, verified) + activation via
      `git config core.hooksPath scripts/hooks`; added
      `scripts/hooks/pre-commit` (private-register content guard per
      HANDOFF + tasks/HANDOFF drift warning) because HANDOFF claims the
      guard exists and nothing backed that claim. *(2026-12-06, kickoff)*
- [x] T8 (R7): CI-lite — `.github/workflows/ci.yml` (build, vet, gofmt
      check, test, scorer selftest; no Go cache — zero deps). *(2026-12-06,
      kickoff; first real run green on the publication push — both jobs
      passed)*
- [x] T9 (R8): handoff drill — scratch clone, follow HANDOFF.md only, record
      result here. *(2026-12-06, kickoff: cold clone of the initial commit;
      a session reading HANDOFF.md alone states active milestone 00, next
      task T9, and the local-only register; the HANDOFF verify block runs
      green in the clone — build/vet/test/selftest pass, hooks activated.)*
- [x] T10 (R3): full `go vet` pass over all packages, fix findings.
      *(2026-12-06, kickoff — clean)*
- [x] T11: owner review of milestone 00 — held in the kickoff session; the
      owner approved the scaffold for commit. The milestone-complete marking
      in HANDOFF lands with the drill record. *(2026-12-06, kickoff)*
- [x] T12: initial commit of the scaffold (owner review first, per plan —
      approved in-session; this commit is it). *(2026-12-06, kickoff)*
