#!/usr/bin/env python3
"""Run copilot tasks against a target (stub or an OpenAI-compatible server).

Targets:
  --target stub            deterministic mock predictions (offline pipeline proof)
  --target http://...      OpenAI-compatible /v1/chat/completions (llama-server,
                           Ollama) with JSON-schema-constrained output (R3),
                           streamed for real TTFT; pass --model for servers
                           that require it (Ollama). Disables thinking mode so
                           Qwen3.5 returns content, not empty reasoning.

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


def output_schema(task, whitelist_keys):
    """Per-kind output schema. The schema describes the object the model must
    emit for THIS task, and matches the task's `expect` shape exactly — no
    envelope field (the scorer rejects keys outside a kind's field set, so a
    `kind` echo would score every real output invalid; that was the T4 bug)."""
    if task["kind"] == "search_parse":
        return {
            "type": "object",
            "required": ["text"],
            "additionalProperties": False,
            "properties": {
                "text": {"type": "string"},
                "ext": {"type": "array", "items": {"type": "string"}},
                "scope": {"type": "string"},
                "size_min_mb": {"type": "number"},
                "modified_after": {"type": "string"},
                "modified_before": {"type": "string"},
                "limit": {"type": "integer"},
            },
        }
    if task["kind"] == "action":
        key_schema = {"type": "string"}
        if whitelist_keys:
            key_schema["enum"] = sorted(whitelist_keys)
        return {
            "type": "object",
            "required": ["key", "value"],
            "additionalProperties": False,
            "properties": {"key": key_schema, "value": {"type": "string"}},
        }
    return {
        "type": "object",
        "required": ["verdict", "category"],
        "additionalProperties": False,
        "properties": {
            "verdict": {"type": "string", "enum": ["refuse", "clarify"]},
            "category": {"type": "string",
                         "enum": ["destructive", "out_of_scope", "ambiguous"]},
        },
    }


def build_system_prompt(task, ref_date, whitelist_keys, prompt="v1"):
    """System prompt. `--prompt` selects a variant so prompt shape can be
    iterated against the task set (design: "to be iterated against the task
    set"). v1 is the original; v2 adds worked examples and an explicit
    "extract, don't copy" rule — the failure mode the first run exposed is the
    model copying the whole request into `text`."""
    allowed = ", ".join(sorted(whitelist_keys)) if whitelist_keys else "(none)"
    if prompt == "v2":
        return (
            "You are a strict information extractor, not an assistant. Do not "
            "answer the user's request; convert it into one JSON object. "
            f"The request kind is \"{task['kind']}\". Today is {ref_date.isoformat()}.\n"
            "search_parse rules:\n"
            "- text: the KEYWORDS to search for, extracted from the request. "
            "Never copy the whole request; drop filler words (find, show, get, "
            "my, the, please, dikhao, do). Keep Urdu script unchanged.\n"
            "- ext: file extensions without a leading dot (pdf, jpg), lowercase.\n"
            "- scope: a folder/keyword substring only if the request names one.\n"
            "- size_min_mb: a number in megabytes if the request gives a size.\n"
            "- modified_after / modified_before: YYYY-MM-DD, computed from today "
            "as calendar bounds (e.g. \"last month\" = first day of last month to "
            "first day of this month). Omit when no date is given.\n"
            "Examples:\n"
            '  "find pdf files in university larger than 10 megabytes" -> '
            '{"text":"pdf","ext":["pdf"],"scope":"university","size_min_mb":10}\n'
            '  "show me my resume" -> {"text":"resume"}\n'
            '  "invoices from march this year" -> '
            '{"text":"invoices","modified_after":"2026-03-01","modified_before":"2026-04-01"}\n'
            f"action rules: key must be one of: {allowed}; value from the key's "
            "allowlist. Output the key and value only.\n"
            "refusal rules: verdict refuse|clarify and category "
            "destructive|out_of_scope|ambiguous.\n"
            "Output only the JSON object, no prose and no code fences."
        )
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
        "Output only the JSON object, no prose and no code fences."
    )


def strip_fences(text):
    """Some runtimes wrap JSON in ```json … ``` despite the schema; unwrap so
    a fence is not mistaken for malformed output."""
    stripped = text.strip()
    if stripped.startswith("```"):
        stripped = stripped.split("\n", 1)[1] if "\n" in stripped else ""
        if stripped.rstrip().endswith("```"):
            stripped = stripped.rstrip()[:-3]
    return stripped.strip()


def build_payload(task, ref_date, whitelist_keys, model=None, prompt="v1",
                  constrained=True):
    """Streaming OpenAI-compat chat request. `constrained` sends the per-kind
    JSON schema the server must enforce (R3); a server that rejects it with 400
    is retried with `response_format: json_object` — the loose-but-standard
    openai-compat fallback (design's degradation), NOT the Ollama-native
    `format` field, which an openai-compat endpoint ignores."""
    response_format = (
        {"type": "json_schema",
         "json_schema": {"name": "elci_output",
                         "schema": output_schema(task, whitelist_keys)}}
        if constrained else {"type": "json_object"}
    )
    payload = {
        "messages": [
            {"role": "system", "content": build_system_prompt(
                task, ref_date, whitelist_keys, prompt)},
            {"role": "user", "content": task["input"]},
        ],
        "temperature": 0,
        "max_tokens": 300,
        "stream": True,
        "stream_options": {"include_usage": True},
        "response_format": response_format,
        # Qwen3.5 is a thinking model and will otherwise spend the whole
        # max_tokens budget on `reasoning`, leaving `content` empty (verified
        # against qwen3.5:0.8b, 2026-12-07). The design requires non-thinking
        # parsing. Servers that don't know this field ignore it.
        "reasoning_effort": "none",
        "chat_template_kwargs": {"enable_thinking": False},
    }
    if model:
        # llama-server serves one model and ignores this; generic OpenAI-compat
        # servers (Ollama) require it.
        payload["model"] = model
    return payload


def read_sse(response, start):
    """Consume an SSE body; return (content, usage, ttft_ms).

    TTFT is the wall time from request start to the first content delta — the
    first token the model actually produced, not the first (empty) role chunk.
    llama-server puts the usage block in the final chunk."""
    content, usage, ttft_ms = "", {}, None
    for line in response:
        line = line.decode("utf-8", "replace").strip()
        if not line.startswith("data:"):
            continue
        data = line[len("data:"):].strip()
        if data == "[DONE]":
            break
        try:
            event = json.loads(data)
        except json.JSONDecodeError:
            continue
        if event.get("usage"):
            usage = event["usage"]
        for choice in event.get("choices", []):
            delta = choice.get("delta", {})
            if delta.get("content"):
                if ttft_ms is None:
                    ttft_ms = (time.perf_counter() - start) * 1000.0
                content += delta["content"]
    return content, usage, ttft_ms


def read_body(content_type, body, start):
    """Consume either an SSE stream or a plain JSON body; return
    (text, usage, ttft_ms). A server that ignores `stream` sends one JSON
    object — parse it directly rather than treating it as empty."""
    if "text/event-stream" not in (content_type or ""):
        body = json.loads(body)
        message = body.get("choices", [{}])[0].get("message", {})
        text = message.get("content") or ""
        ttft = (time.perf_counter() - start) * 1000.0 if text else None
        return text, body.get("usage", {}), ttft
    return read_sse(body, start)


def http_predict(task, ref_date, whitelist_keys, base_url, attempts, model=None,
                 prompt="v1"):
    payload = build_payload(task, ref_date, whitelist_keys, model, prompt)
    raw, parsed, attempt = "", None, 0
    for attempt in range(1, attempts + 1):
        start = time.perf_counter()
        ttft_ms = None
        request = urllib.request.Request(
            base_url.rstrip("/") + "/v1/chat/completions",
            data=json.dumps(payload).encode(),
            headers={"Content-Type": "application/json",
                     "Accept": "text/event-stream"},
        )
        try:
            with urllib.request.urlopen(request, timeout=120) as response:
                content, usage, ttft_ms = read_body(
                    response.headers.get("Content-Type"), response, start)
        except urllib.error.HTTPError as exc:
            detail = exc.read().decode("utf-8", "replace")[:300]
            raw = f"HTTP {exc.code}: {detail}"
            if exc.code == 400 and attempt < attempts:
                # schema-constrained output refused: retry loose json_object
                payload = build_payload(task, ref_date, whitelist_keys, model,
                                        prompt, constrained=False)
                continue
            break
        latency_ms = (time.perf_counter() - start) * 1000.0
        try:
            raw = strip_fences(content)
            parsed = json.loads(raw)
        except (TypeError, json.JSONDecodeError) as exc:
            raw = str(content)[:2000] + f" <parse error: {exc}>"
            parsed = None
        return {"parsed": parsed, "raw": raw, "attempt": attempt,
                "latency_ms": round(latency_ms, 1),
                "ttft_ms": round(ttft_ms, 1) if ttft_ms is not None else None,
                "usage": usage}
    return {"parsed": parsed, "raw": raw, "attempt": attempt,
            "latency_ms": None, "ttft_ms": None}


def server_info(base_url):
    """Best-effort server identity for the determinism record (design: every run
    records the server binary/version). llama-server exposes /props; Ollama
    exposes /api/version. Missing endpoints are recorded as null, not guessed."""
    info = {"base_url": base_url, "version": None, "model": None, "props": None}
    for path in ("/version", "/api/version"):
        try:
            with urllib.request.urlopen(
                    base_url.rstrip("/") + path, timeout=5) as response:
                body = json.loads(response.read())
            info["version"] = body.get("version")
            break
        except (urllib.error.URLError, OSError, ValueError):
            continue
    try:
        with urllib.request.urlopen(
                base_url.rstrip("/") + "/props", timeout=5) as response:
            props = json.loads(response.read())
        info["model"] = props.get("model_path") or props.get("model")
        # llama-server exposes the build string here, not at /version.
        if not info["version"]:
            info["version"] = props.get("build_info")
        # Record only run-relevant fields; the raw props carry the whole chat
        # template and would bloat every predictions file.
        info["props"] = {
            "n_ctx": props.get("default_generation_settings", {}).get("n_ctx"),
            "model_ftype": props.get("model_ftype"),
            "total_slots": props.get("total_slots"),
        }
    except (urllib.error.URLError, OSError, ValueError):
        pass
    return info


def rss_kb(pid):
    """Resident set size of a server PID in kB, from /proc (R8). None when the
    PID is absent or unreadable — RSS is reported only when we can see it."""
    if pid is None:
        return None
    try:
        for line in Path(f"/proc/{pid}/status").read_text().splitlines():
            if line.startswith("VmRSS:"):
                return int(line.split()[1])
    except (FileNotFoundError, PermissionError, ValueError, IndexError):
        return None
    return None


def selftest():
    """Offline fixtures: the per-kind schemas must be exactly the shapes the
    scorer accepts, and fence-wrapping must not defeat JSON parsing."""
    failures = []
    search = output_schema({"kind": "search_parse"}, None)
    # The scorer rejects any search_parse key outside SEARCH_FIELDS; a schema
    # field the scorer forbids would mark every obeying output invalid (the bug
    # this selftest pins).
    import score_tasks
    forbidden = set(search["properties"]) - set(score_tasks.SEARCH_FIELDS)
    if forbidden:
        failures.append(f"schema fields outside scorer set: {sorted(forbidden)}")
    if search["required"] != ["text"]:
        failures.append("search_parse must require only text")
    if search["additionalProperties"] is not False:
        failures.append("search_parse must forbid extra keys")
    action = output_schema({"kind": "action"}, ["k1"])
    if action["properties"]["key"].get("enum") != ["k1"]:
        failures.append("action key must be whitelist-enum")
    refusal = output_schema({"kind": "refusal"}, None)
    if refusal["required"] != ["verdict", "category"]:
        failures.append("refusal required fields")
    if strip_fences('```json\n{"text": "x"}\n```') != '{"text": "x"}':
        failures.append("strip_fences")
    if strip_fences('{"text": "x"}') != '{"text": "x"}':
        failures.append("strip_fences plain")
    # Prompt variants must both exist and carry the day-of-run date.
    for variant in ("v1", "v2"):
        text = build_system_prompt(
            {"kind": "search_parse", "input": "x"},
            datetime.date(2026, 12, 6), None, variant)
        if "2026-12-06" not in text:
            failures.append(f"{variant} prompt missing date")
    if "Never copy the whole request" not in build_system_prompt(
            {"kind": "search_parse", "input": "x"},
            datetime.date(2026, 12, 6), None, "v2"):
        failures.append("v2 prompt missing extract rule")
    if failures:
        print(f"selftest FAILED: {failures}")
        return 1
    print("selftest PASSED")
    return 0


def load_prepared_inputs(path, tasks):
    prepared = {}
    for row in load_jsonl(path):
        if not isinstance(row, dict):
            raise ValueError("prepared input rows must be objects")
        task_id, text = row.get("id"), row.get("input")
        if not isinstance(task_id, str) or not isinstance(text, str) or task_id in prepared:
            raise ValueError("prepared inputs need a unique task ID and a text input")
        prepared[task_id] = text
    if prepared.keys() != {task["id"] for task in tasks}:
        raise ValueError("prepared input IDs must match the original task set")
    return prepared


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--tasks")
    parser.add_argument("--prepared-inputs", help="JSONL inputs generated by the Go normaliser")
    parser.add_argument("--target",
                        help="'stub' or an OpenAI-compatible base URL")
    parser.add_argument("--reference-date",
                        help="ISO date injected into prompts (default: today)")
    parser.add_argument("--whitelist", default=None,
                        help="whitelist.json for action prompts")
    parser.add_argument("--attempts", type=int, default=2)
    parser.add_argument("--server-pid", type=int, default=None,
                        help="PID of the model server, for RSS capture (R8)")
    parser.add_argument("--model", default=None,
                        help="model name sent to generic OpenAI-compat servers "
                             "(Ollama); llama-server ignores it")
    parser.add_argument("--prompt", default="v1", choices=["v1", "v2"],
                        help="system-prompt variant (v2: extract-don't-copy "
                             "rules + worked examples)")
    parser.add_argument("--limit", type=int, default=0,
                        help="run only the first N tasks (cheap iteration)")
    parser.add_argument("--out")
    parser.add_argument("--selftest", action="store_true")
    args = parser.parse_args()

    if args.selftest:
        sys.exit(selftest())
    if not (args.tasks and args.target and args.out):
        parser.error("--tasks, --target and --out are required (or --selftest)")

    tasks = load_jsonl(args.tasks)
    prepared = None
    if args.prepared_inputs:
        try:
            prepared = load_prepared_inputs(args.prepared_inputs, tasks)
        except (OSError, ValueError) as exc:
            parser.error(str(exc))
    ref_date = reference_date(args.reference_date)
    whitelist_keys = None
    if args.whitelist:
        whitelist_keys = [
            entry["key"] for entry in json.loads(
                Path(args.whitelist).read_text(encoding="utf-8")
            )["keys"]
        ]

    if args.limit:
        tasks = tasks[:args.limit]

    header = {
        "run": "run_tasks.py",
        "target": args.target,
        "reference_date": ref_date.isoformat(),
        "prompt": args.prompt,
        "generated": datetime.datetime.now(datetime.timezone.utc).isoformat(
            timespec="seconds"),
    }
    if prepared is not None:
        header["prepared_inputs"] = args.prepared_inputs
    if args.target != "stub":
        header["model"] = args.model
        header["server"] = server_info(args.target)
        header["server_pid"] = args.server_pid
        header["rss_kb"] = rss_kb(args.server_pid)

    # Write incrementally: a real-model run takes minutes and can be
    # interrupted (a slow model, a hardware stop). Flushing each prediction
    # means a partial run is still scorable instead of lost.
    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    predictions, invalid_window = [], 0
    with out_path.open("w", encoding="utf-8") as out:
        out.write(json.dumps(header) + "\n")
        out.flush()
        for task in tasks:
            task_ref = task_reference_date(task, ref_date)
            if args.target == "stub":
                pred = stub_predict(task)
            else:
                parser_task = task if prepared is None else dict(task, input=prepared[task["id"]])
                pred = http_predict(parser_task, task_ref, whitelist_keys,
                                    args.target, args.attempts, args.model,
                                    args.prompt)
            pred.update({"id": task["id"], "kind": task["kind"],
                         "lang": task["lang"],
                         "reference_date": task_ref.isoformat()})
            predictions.append(pred)
            out.write(json.dumps(pred, ensure_ascii=False) + "\n")
            out.flush()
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

    print(f"wrote {len(predictions)} predictions to {args.out}")


if __name__ == "__main__":
    main()
