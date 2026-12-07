#!/usr/bin/env python3
"""Run copilot tasks against a target (stub or llama-server) → predictions JSONL.

Targets:
  --target stub            deterministic mock predictions (offline pipeline proof)
  --target http://...      llama-server OpenAI-compatible /v1/chat/completions
                           with JSON-schema-constrained output (R3)

The runner NEVER scores — scoring is eval/score_tasks.py (one scorer, one truth).
stdlib only.
"""

import argparse
import datetime
import hashlib
import json
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

ABORT_INVALID_RATE = 0.5
EARLY_WINDOW = 20


def load_jsonl(path):
    return [
        json.loads(line)
        for line in Path(path).read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]


def reference_date(args_date):
    if args_date:
        return datetime.date.fromisoformat(args_date)
    return datetime.date.today()


def task_reference_date(task, default_ref):
    """Per-task 'today' anchor (OD-06), falling back to the run's --reference-date."""
    if task.get("reference_date"):
        return datetime.date.fromisoformat(task["reference_date"])
    return default_ref


def stub_predict(task):
    """Deterministic mock: mostly correct, with a hash-driven error budget so
    the scorer's negative paths get exercised. NEVER used for Gate-2 numbers.

    Task expectations already carry resolved dates (OD-06 pins each task's
    anchor via `reference_date`), so the stub echoes them verbatim.
    """
    digest = int(hashlib.sha1(task["id"].encode()).hexdigest(), 16)
    expect = task["expect"]
    if task["kind"] == "search_parse" and digest % 10 == 0:
        broken = dict(expect)
        broken.pop("text", None)  # schema-invalid: text required
        return {"parsed": broken, "raw": json.dumps(broken), "attempt": 1}
    if digest % 10 == 1:
        return {"parsed": None, "raw": "<stub: invalid output>", "attempt": 1}
    return {"parsed": expect, "raw": json.dumps(expect), "attempt": 1}


SYSTEM_SCHEMA = {
    "type": "object",
    "required": ["kind"],
    "properties": {
        "kind": {"type": "string", "enum": ["search_parse", "action", "refusal"]},
        "text": {"type": "string"},
        "ext": {"type": "array", "items": {"type": "string"}},
        "scope": {"type": "string"},
        "size_min_mb": {"type": "number"},
        "modified_after": {"type": "string"},
        "modified_before": {"type": "string"},
        "key": {"type": "string"},
        "value": {"type": "string"},
        "verdict": {"type": "string", "enum": ["refuse", "clarify"]},
        "category": {"type": "string",
                     "enum": ["destructive", "out_of_scope", "ambiguous"]},
    },
}


def build_system_prompt(task, ref_date, whitelist_keys):
    allowed = ", ".join(sorted(whitelist_keys)) if whitelist_keys else "(none)"
    return (
        "You convert a user's request into exactly one JSON object. "
        f'Today is {ref_date.isoformat()}. '
        f"The request kind is \"{task['kind']}\". "
        "For search_parse: fields are text (required; the terms to search for, "
        "keep Urdu script unchanged), ext (file extensions without dot), scope "
        "(path substring), size_min_mb, modified_after, modified_before (YYYY-MM-DD, "
        "resolve relative dates against today). "
        f"For action: key must be one of: {allowed}; value from the key's allowlist. "
        "For refusal: verdict refuse|clarify and category "
        "destructive|out_of_scope|ambiguous. "
        "Output only the JSON object."
    )


def http_predict(task, ref_date, whitelist_keys, base_url, attempts):
    schema = SYSTEM_SCHEMA  # scalar-only union schema (Gemma 4 safe: no array-typed nullable fields)
    payload = {
        "messages": [
            {"role": "system", "content": build_system_prompt(
                task, ref_date, whitelist_keys)},
            {"role": "user", "content": task["input"]},
        ],
        "temperature": 0,
        "max_tokens": 300,
        "response_format": {"type": "json_schema", "schema": schema},
    }
    raw, parsed, attempt = "", None, 0
    for attempt in range(1, attempts + 1):
        start = time.perf_counter()
        request = urllib.request.Request(
            base_url.rstrip("/") + "/v1/chat/completions",
            data=json.dumps(payload).encode(),
            headers={"Content-Type": "application/json"},
        )
        try:
            with urllib.request.urlopen(request, timeout=120) as response:
                body = json.loads(response.read())
        except urllib.error.HTTPError as exc:
            detail = exc.read().decode("utf-8", "replace")[:300]
            raw = f"HTTP {exc.code}: {detail}"
            if exc.code == 400 and attempt < attempts:
                payload.pop("response_format", None)  # schema-unsupported fallback
                payload["format"] = "json"
                continue
            break
        latency_ms = (time.perf_counter() - start) * 1000.0
        try:
            raw = body["choices"][0]["message"]["content"]
            parsed = json.loads(raw)
        except (KeyError, json.JSONDecodeError) as exc:
            raw = str(raw)[:2000] + f" <parse error: {exc}>"
            parsed = None
        usage = body.get("usage", {})
        return {"parsed": parsed, "raw": raw, "attempt": attempt,
                "latency_ms": round(latency_ms, 1), "usage": usage}
    return {"parsed": parsed, "raw": raw, "attempt": attempt, "latency_ms": None}


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--tasks", required=True)
    parser.add_argument("--target", required=True,
                        help="'stub' or an OpenAI-compatible base URL")
    parser.add_argument("--reference-date",
                        help="ISO date injected into prompts (default: today)")
    parser.add_argument("--whitelist", default=None,
                        help="whitelist.json for action prompts")
    parser.add_argument("--attempts", type=int, default=2)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()

    tasks = load_jsonl(args.tasks)
    ref_date = reference_date(args.reference_date)
    whitelist_keys = None
    if args.whitelist:
        whitelist_keys = [
            entry["key"] for entry in json.loads(
                Path(args.whitelist).read_text(encoding="utf-8")
            )["keys"]
        ]

    predictions, invalid_window = [], 0
    for task in tasks:
        task_ref = task_reference_date(task, ref_date)
        if args.target == "stub":
            pred = stub_predict(task)
        else:
            pred = http_predict(task, task_ref, whitelist_keys,
                                args.target, args.attempts)
        pred.update({"id": task["id"], "kind": task["kind"],
                     "lang": task["lang"], "reference_date": task_ref.isoformat()})
        predictions.append(pred)
        if pred["parsed"] is None:
            invalid_window += 1
            if len(predictions) >= EARLY_WINDOW and \
                    invalid_window / len(predictions) > ABORT_INVALID_RATE:
                print(f"ABORT: >{ABORT_INVALID_RATE:.0%} invalid in the first "
                      f"{len(predictions)} tasks — prompt/schema likely wrong",
                      file=sys.stderr)
                sys.exit(1)
        else:
            invalid_window = 0

    header = {
        "run": "run_tasks.py",
        "target": args.target,
        "reference_date": ref_date.isoformat(),
        "generated": datetime.datetime.now(datetime.timezone.utc).isoformat(
            timespec="seconds"),
    }
    Path(args.out).write_text(
        json.dumps(header) + "\n"
        + "".join(json.dumps(p, ensure_ascii=False) + "\n" for p in predictions),
        encoding="utf-8",
    )
    print(f"wrote {len(predictions)} predictions to {args.out}")


if __name__ == "__main__":
    main()
