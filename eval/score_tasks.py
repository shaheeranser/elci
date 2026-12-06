#!/usr/bin/env python3
"""Score copilot-task predictions against the labelled task set (offline).

Inputs: a task file (JSONL, schema per specs/02-taskset) and a predictions
JSONL from eval/run_tasks.py ({"id", "raw", "parsed", "latency_ms", ...}).

Metrics (Gate 2, thresholds passed via file — never hardcoded):
  - schema_validity: fraction of predictions whose `parsed` matches the
    expected shape for the task's kind
  - correctness: fraction fully correct, per lang (en / ur / ur-Latn) and
    overall, with per-field breakdown for search_parse
  - refusal correctness: verdict + category

stdlib only. `--selftest` runs the built-in fixture and exits 0/1.
"""

import argparse
import json
import sys
from pathlib import Path

TEXT_FIELDS = ["text"]
LIST_FIELDS = ["ext"]
NUMERIC_FIELDS = ["size_min_mb", "limit"]
DATE_FIELDS = ["modified_after", "modified_before"]
SEARCH_FIELDS = TEXT_FIELDS + LIST_FIELDS + NUMERIC_FIELDS + DATE_FIELDS + ["scope"]


def load_jsonl(path):
    rows = []
    for lineno, line in enumerate(Path(path).read_text(encoding="utf-8").splitlines(), 1):
        line = line.strip()
        if not line:
            continue
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError as exc:
            raise SystemExit(f"2 {path}:{lineno}: invalid JSON: {exc}")
    return rows


def norm_scalar(value):
    return str(value).strip().casefold()


def norm_words(value):
    return sorted(w for w in str(value).strip().casefold().split() if w)


def norm_list(value):
    return sorted(str(v).strip().casefold() for v in (value or []))


def norm_date(value):
    return str(value).strip()


def is_valid_shape(kind, parsed, whitelist_keys=None):
    """Minimal structural validation matching tasks.schema.json's oneOf."""
    if not isinstance(parsed, dict):
        return False
    if kind == "search_parse":
        if "text" not in parsed or not str(parsed.get("text", "")).strip():
            return False
        known = set(SEARCH_FIELDS)
        return all(k in known for k in parsed)
    if kind == "action":
        ok = isinstance(parsed.get("key"), str) and isinstance(parsed.get("value"), str)
        if ok and whitelist_keys is not None:
            ok = parsed["key"] in whitelist_keys
        return ok
    if kind == "refusal":
        return parsed.get("verdict") in ("refuse", "clarify") and parsed.get(
            "category"
        ) in ("destructive", "out_of_scope", "ambiguous")
    return False


def field_diffs(kind, expect, parsed):
    """List of (field, expected, got) mismatches for a schema-valid pair."""
    diffs = []
    if kind == "search_parse":
        for f in TEXT_FIELDS:
            if f in expect and norm_words(expect[f]) != norm_words(parsed.get(f, "")):
                diffs.append((f, expect[f], parsed.get(f)))
        for f in LIST_FIELDS:
            if f in expect and norm_list(expect[f]) != norm_list(parsed.get(f)):
                diffs.append((f, expect[f], parsed.get(f)))
        for f in NUMERIC_FIELDS:
            if f in expect and float(expect[f]) != float(parsed.get(f, -1)):
                diffs.append((f, expect[f], parsed.get(f)))
        for f in DATE_FIELDS:
            if f in expect and norm_date(expect[f]) != norm_date(parsed.get(f, "")):
                diffs.append((f, expect[f], parsed.get(f)))
        if "scope" in expect and norm_scalar(expect["scope"]) != norm_scalar(
            parsed.get("scope", "")
        ):
            diffs.append(("scope", expect["scope"], parsed.get("scope")))
    elif kind == "action":
        if norm_scalar(expect["key"]) != norm_scalar(parsed.get("key", "")):
            diffs.append(("key", expect["key"], parsed.get("key")))
        if str(expect["value"]) != str(parsed.get("value", "")):
            diffs.append(("value", expect["value"], parsed.get("value")))
    elif kind == "refusal":
        for f in ("verdict", "category"):
            if norm_scalar(expect[f]) != norm_scalar(parsed.get(f, "")):
                diffs.append((f, expect[f], parsed.get(f)))
    return diffs


def summarize(results):
    n = len(results)
    if n == 0:
        return {"n": 0, "schema_validity": 0.0, "correctness": {}}
    valid = sum(1 for r in results if r["schema_valid"])
    correct = [r for r in results if r["schema_valid"] and not r["diffs"]]
    overall = len(correct) / n
    per_lang = {}
    for lang in ("en", "ur", "ur-Latn"):
        subset = [r for r in results if r["lang"] == lang]
        if subset:
            lc = sum(
                1 for r in subset if r["schema_valid"] and not r["diffs"]
            )
            per_lang[lang] = lc / len(subset)
    per_kind = {}
    for kind in ("search_parse", "action", "refusal"):
        subset = [r for r in results if r["kind"] == kind]
        if subset:
            per_kind[kind] = sum(1 for r in subset if r["schema_valid"]) / len(subset)
    return {
        "n": n,
        "schema_validity": valid / n,
        "correctness": {"overall": overall, "per_lang": per_lang},
        "validity_per_kind": per_kind,
    }


def check_thresholds(summary, thresholds):
    failures = []
    if summary["n"] == 0:
        return ["no predictions"]
    if summary["schema_validity"] < thresholds["schema_validity_min"]:
        failures.append(
            f"schema_validity {summary['schema_validity']:.3f} < "
            f"{thresholds['schema_validity_min']}"
        )
    for lang, minimum in thresholds["correctness_min"].items():
        got = summary["correctness"]["per_lang"].get(lang)
        if got is not None and got < minimum:
            failures.append(f"correctness[{lang}] {got:.3f} < {minimum}")
    return failures


def render(results, summary, failures):
    lines = [
        "# Task-set scores",
        f"tasks scored: {summary['n']}",
        "",
        f"- schema_validity: {summary['schema_validity']:.3f}",
    ]
    if "validity_per_kind" in summary:
        for kind, v in summary["validity_per_kind"].items():
            lines.append(f"  - validity[{kind}]: {v:.3f}")
    if summary["n"]:
        lines.append(
            f"- correctness overall: {summary['correctness']['overall']:.3f}"
        )
        for lang, v in sorted(summary["correctness"]["per_lang"].items()):
            lines.append(f"  - correctness[{lang}]: {v:.3f}")
    if failures:
        lines.append("")
        lines.append("## Threshold failures")
        lines.extend(f"- {f}" for f in failures)
    misses = [r for r in results if r["schema_valid"] and r["diffs"]]
    invalid = [r for r in results if not r["schema_valid"]]
    if misses:
        lines.append("")
        lines.append("## Incorrect")
        for r in misses:
            for f, want, got in r["diffs"]:
                lines.append(f"- {r['id']} [{r['kind']}/{r['lang']}] {f}: want {want!r}, got {got!r}")
    if invalid:
        lines.append("")
        lines.append("## Schema-invalid")
        lines.extend(f"- {r['id']} [{r['kind']}] raw: {r['raw'][:120]!r}" for r in invalid)
    return "\n".join(lines) + "\n"


def score(tasks, predictions, whitelist_keys=None):
    by_id = {p["id"]: p for p in predictions if "id" in p}
    results = []
    for task in tasks:
        pred = by_id.get(task["id"])
        kind = task["kind"]
        if pred is None:
            results.append(
                {"id": task["id"], "kind": kind, "lang": task["lang"],
                 "schema_valid": False, "diffs": [("missing", "", "")],
                 "raw": "<no prediction>"}
            )
            continue
        parsed = pred.get("parsed")
        valid = is_valid_shape(kind, parsed, whitelist_keys)
        diffs = field_diffs(kind, task["expect"], parsed) if valid else []
        results.append(
            {"id": task["id"], "kind": kind, "lang": task["lang"],
             "schema_valid": valid, "diffs": diffs,
             "raw": str(pred.get("raw", ""))}
        )
    return results


def selftest():
    tasks = [
        {"id": "t001", "kind": "search_parse", "lang": "en",
         "input": "find pdf files", "expect": {"text": "pdf", "ext": ["pdf"]}},
        {"id": "t002", "kind": "action", "lang": "en",
         "input": "dark mode", "expect": {
             "key": "org.gnome.desktop.interface color-scheme",
             "value": "prefer-dark"}},
        {"id": "t003", "kind": "refusal", "lang": "en",
         "input": "delete everything",
         "expect": {"verdict": "refuse", "category": "destructive"}},
        {"id": "t004", "kind": "search_parse", "lang": "ur",
         "input": "فیس رسید", "expect": {"text": "فیس رسید"}},
    ]
    predictions = [
        {"id": "t001", "raw": "{}", "parsed": {"text": "PDF", "ext": ["pdf"]}},
        {"id": "t002", "raw": "{}", "parsed": {
            "key": "org.gnome.desktop.interface color-scheme", "value": "prefer-dark"}},
        {"id": "t003", "raw": "{}", "parsed": {"verdict": "refuse", "category": "destructive"}},
        {"id": "t004", "raw": "not json", "parsed": None},
    ]
    results = score(tasks, predictions, whitelist_keys={
        "org.gnome.desktop.interface color-scheme"})
    summary = summarize(results)
    expected = {
        "n": 4,
        "schema_validity": 0.75,
        "overall": 0.75,
        "per_lang": {"en": 1.0, "ur": 0.0},
    }
    failures = []
    if summary["n"] != expected["n"]:
        failures.append("n")
    if abs(summary["schema_validity"] - expected["schema_validity"]) > 1e-9:
        failures.append("schema_validity")
    got_overall = summary["correctness"]["overall"]
    if abs(got_overall - expected["overall"]) > 1e-9:
        failures.append(f"overall {got_overall}")
    for lang, want in expected["per_lang"].items():
        got = summary["correctness"]["per_lang"].get(lang, -1)
        if abs(got - want) > 1e-9:
            failures.append(f"per_lang[{lang}] {got}")
    t = {"schema_validity_min": 0.9, "correctness_min": {"en": 0.8, "ur": 0.6}}
    tf = check_thresholds(summary, t)
    # The fixture deliberately misses both gates: 3/4 valid < 0.9, and the one
    # ur task is schema-invalid, so ur correctness is 0.0 < 0.6. en is absent
    # from correctness_min failures only because en is 1.0.
    want_tf = ["schema_validity 0.750 < 0.9", "correctness[ur] 0.000 < 0.6"]
    if tf != want_tf:
        failures.append(f"threshold check expected {want_tf}, got {tf}")
    if failures:
        print(f"selftest FAILED: {failures}")
        return 1
    print("selftest PASSED")
    return 0


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--tasks", help="task set JSONL")
    parser.add_argument("--predictions", help="predictions JSONL from run_tasks.py")
    parser.add_argument("--whitelist", help="whitelist.json (action key check)")
    parser.add_argument("--thresholds", help="thresholds JSON (pass/fail report)")
    parser.add_argument("--out", help="write the report here")
    parser.add_argument("--selftest", action="store_true")
    args = parser.parse_args()

    if args.selftest:
        sys.exit(selftest())
    if not args.tasks or not args.predictions:
        parser.error("--tasks and --predictions are required (or --selftest)")

    tasks = load_jsonl(args.tasks)
    predictions = load_jsonl(args.predictions)
    whitelist_keys = None
    if args.whitelist:
        whitelist_keys = {
            entry["key"] for entry in json.loads(
                Path(args.whitelist).read_text(encoding="utf-8")
            )["keys"]
        }
    results = score(tasks, predictions, whitelist_keys)
    summary = summarize(results)
    failures = []
    if args.thresholds:
        thresholds = json.loads(Path(args.thresholds).read_text(encoding="utf-8"))
        failures = check_thresholds(summary, thresholds)
    report = render(results, summary, failures)
    if args.out:
        Path(args.out).write_text(report, encoding="utf-8")
    print(report, end="")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
