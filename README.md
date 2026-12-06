# Elçi (elci)

**Elçi** — Turkish for *envoy*: one sent to act on your behalf. Elçi is a local
copilot for low-end Linux laptops: it turns natural language (English, Urdu,
Roman Urdu) into structured search queries and whitelisted desktop actions,
supervising a small local LLM (0.8–4B) and delegating document search to the
[Kensaku](https://github.com/yjid/kensaku) engine running as a sidecar.

Kensaku searches. Elçi acts.

> Contains code/binaries derived from [Kensaku](https://github.com/yjid/kensaku),
> © 2026 Yash Jangid, MIT License — see [NOTICE.md](NOTICE.md).

## Status

Research and scaffolding phase. The authoritative plan of record is the
committed spec tree — start at [AGENTS.md](AGENTS.md).

## Quickstart (development)

```sh
go build ./... && go vet ./... && go test ./...   # must be green before any task
python3 eval/score_tasks.py --selftest            # task scorer fixture
```

## The name

*elçi* (from *el*, "foreign land" + agentive suffix) — an envoy or delegate
carrying out business on a ruler's behalf. The ASCII form `elci` is used for
the binary, module path, and repo; the diacritic form is used in prose.
