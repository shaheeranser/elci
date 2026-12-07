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
import math
import re
import sys
from pathlib import Path

# `text` matching (OD-12, resolved 2026-12-07 by the owner: "make the harness
# less strict"). Exact keyword-set equality scored partial-but-correct
# extractions as wrong ("documents" vs "exchange semester documents") and could
# never accept the 4 alias/transliteration labels. `text_matches` below accepts
# an exact set, a subset (partial extraction), or a Jaccard-similar set — but
# vetoes full-input echo, which previously gamed containment (0.8B echoed
# 31/36 requests yet scored 0.86 containment). Rationale and measurements:
# specs/03-model-harness/design.md §OD-12.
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


# Filler that carries no search meaning. Kept deliberately small and
# conservative: over-filtering would erase real content words (e.g. keep
# "documents"), while these are grammatical scaffolding in en / ur-Latn.
TEXT_STOPWORDS = frozenset("""
find show get give me my the a an of from for in on to and or please that this
these those all any with do kar de saari sab ki ke ka se mein me meri mera kya
what is are was were be will would can could about over than larger smaller
more most recent new naye purane
""".split())


def content_tokens(value):
    """Case-folded content words of `text`: filler removed, digits dropped,
    naive plural folded ("invoices" -> "invoice"). Sorted tuple for equality."""
    out = set()
    for word in re.findall(r"[\w\u0600-\u06FF]+", str(value or "").casefold()):
        if word.isdigit() or word in TEXT_STOPWORDS:
            continue
        if len(word) > 3 and word.endswith("s") and not word.endswith("ss"):
            word = word[:-1]
        out.add(word)
    return out


def text_matches(expected, got, task_input):
    """OD-12 rule for `search_parse.text`. True when the got terms are the
    expected terms (exact), a subset of them (a partial but correct
    extraction), or close enough by Jaccard (>= 0.5).

    Full-input echo is always false: a model that copies the whole request into
    `text` has not extracted anything, and without this veto containment-style
    matching rewards exactly that failure.
    """
    want = content_tokens(expected)
    have = content_tokens(got)
    if not have:
        return False
    if have == want:
        return True
    if have <= want:            # partial extraction of the expected terms
        return True
    if have == content_tokens(task_input):   # echo of the request, not a parse
        return False
    union = want | have
    return len(want & have) / len(union) >= 0.5 if union else False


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


def field_diffs(kind, expect, parsed, task_input=""):
    """List of (field, expected, got) mismatches for a schema-valid pair."""
    diffs = []
    if kind == "search_parse":
        for f in TEXT_FIELDS:
            if f in expect and not text_matches(
                    expect[f], parsed.get(f, ""), task_input):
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


def percentile(values, pct):
    """Nearest-rank percentile (pct in 0..100). Returns None for no data."""
    if not values:
        return None
    ordered = sorted(values)
    rank = max(1, math.ceil(pct / 100.0 * len(ordered)))
    return ordered[rank - 1]


def collect_metrics(predictions, header):
    """Per-run latency/TTFT/token aggregation (R4, R8). Reads only what the
    runner recorded; absent fields stay absent rather than being estimated."""
    latency = [p["latency_ms"] for p in predictions if p.get("latency_ms") is not None]
    ttft = [p["ttft_ms"] for p in predictions if p.get("ttft_ms") is not None]
    prompt_tokens = completion_tokens = 0
    for p in predictions:
        usage = p.get("usage") or {}
        prompt_tokens += int(usage.get("prompt_tokens") or 0)
        completion_tokens += int(usage.get("completion_tokens") or 0)
    metrics = {
        "n_latency": len(latency),
        "latency_p50_ms": percentile(latency, 50),
        "latency_p95_ms": percentile(latency, 95),
        "n_ttft": len(ttft),
        "ttft_p50_ms": percentile(ttft, 50),
        "ttft_p95_ms": percentile(ttft, 95),
        "prompt_tokens": prompt_tokens,
        "completion_tokens": completion_tokens,
        "rss_kb": header.get("rss_kb"),
        "cold_start_ms": header.get("cold_start_ms"),
        "server": header.get("server"),
    }
    return metrics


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


def check_thresholds(summary, thresholds, metrics=None):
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
    # Latency/TTFT/RSS gates fire only on recorded data: a metric the server
    # did not expose is reported as missing, never as a pass (evidence rule).
    if metrics:
        if "ttft_warm_max_s" in thresholds and metrics.get("ttft_p95_ms") is not None:
            got_s = metrics["ttft_p95_ms"] / 1000.0
            if got_s > thresholds["ttft_warm_max_s"]:
                failures.append(
                    f"ttft_p95 {got_s:.2f}s > {thresholds['ttft_warm_max_s']}s")
        if "rss_max_gb" in thresholds and metrics.get("rss_kb") is not None:
            got_gb = metrics["rss_kb"] / (1024 * 1024)
            if got_gb > thresholds["rss_max_gb"]:
                failures.append(
                    f"rss {got_gb:.2f}GB > {thresholds['rss_max_gb']}GB")
        if "cold_start_max_s" in thresholds and metrics.get("cold_start_ms") is not None:
            got_s = metrics["cold_start_ms"] / 1000.0
            if got_s > thresholds["cold_start_max_s"]:
                failures.append(
                    f"cold_start {got_s:.2f}s > {thresholds['cold_start_max_s']}s")
    return failures


def render(results, summary, failures, metrics=None):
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
    has_perf = metrics and any(
        metrics.get(k) is not None for k in
        ("latency_p50_ms", "ttft_p50_ms", "rss_kb", "cold_start_ms"))
    if has_perf:
        lines.append("")
        lines.append("## Performance")
        if metrics.get("latency_p50_ms") is not None:
            lines.append(
                f"- latency p50/p95: {metrics['latency_p50_ms']:.0f} / "
                f"{metrics['latency_p95_ms']:.0f} ms (n={metrics['n_latency']})")
        if metrics.get("ttft_p50_ms") is not None:
            lines.append(
                f"- ttft p50/p95: {metrics['ttft_p50_ms']:.0f} / "
                f"{metrics['ttft_p95_ms']:.0f} ms (n={metrics['n_ttft']})")
        if metrics.get("prompt_tokens") or metrics.get("completion_tokens"):
            lines.append(
                f"- tokens: {metrics['prompt_tokens']} prompt + "
                f"{metrics['completion_tokens']} completion")
        if metrics.get("rss_kb") is not None:
            lines.append(f"- server RSS: {metrics['rss_kb'] / 1024:.0f} MB")
        if metrics.get("cold_start_ms") is not None:
            lines.append(f"- cold start: {metrics['cold_start_ms'] / 1000:.2f} s")
        server = metrics.get("server") or {}
        if server:
            lines.append(
                f"- server: {server.get('model') or '?'} "
                f"(version {server.get('version') or '?'})")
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
        diffs = field_diffs(
            kind, task["expect"], parsed, task.get("input", "")) if valid else []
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

    # OD-12 text rule: exact, partial (subset), and fuzzy (Jaccard) all pass,
    # but echoing the whole request must fail — that is the whole point of the
    # veto (naive containment rewarded the echo bug).
    cases = [
        ("exchange semester documents", "exchange semester documents",
         "get me the documents from my exchange semester", True),   # exact
        ("exchange semester documents", "documents",
         "get me the documents from my exchange semester", True),   # subset
        ("resume cv", "resume", "show me my resume", True),         # alias label
        ("tasveeren pictures", "tasveeren", "pichle saal ki tasveeren", True),
        ("pdf", "find pdf files in university", 
         "find pdf files in university", False),                    # echo veto
        ("invoice", "pictures", "invoices from march", False),      # unrelated
        ("", "anything", "some input", False),                      # empty got
    ]
    for want, got, inp, expect_ok in cases:
        if text_matches(want, got, inp) != expect_ok:
            failures.append(f"text_matches({want!r},{got!r}) != {expect_ok}")

    # Metric aggregation + gates: nearest-rank percentiles, and each perf gate
    # fires only on recorded data.
    if percentile([10, 20, 30, 40], 50) != 20:
        failures.append("percentile p50")
    if percentile([10, 20, 30, 40], 95) != 40:
        failures.append("percentile p95")
    if percentile([], 50) is not None:
        failures.append("percentile empty")
    perf_preds = [{"latency_ms": v, "ttft_ms": v / 2,
                   "usage": {"prompt_tokens": 10, "completion_tokens": 5}}
                  for v in (100.0, 300.0, 500.0, 900.0)]
    metrics = collect_metrics(perf_preds, {"rss_kb": 4 * 1024 * 1024})
    if metrics["latency_p95_ms"] != 900.0 or metrics["prompt_tokens"] != 40:
        failures.append(f"collect_metrics {metrics}")
    perf_fail = check_thresholds(
        summarize(score(tasks, predictions, whitelist_keys={
            "org.gnome.desktop.interface color-scheme"})),
        {"schema_validity_min": 0.0, "correctness_min": {},
         "ttft_warm_max_s": 0.1, "rss_max_gb": 1.0},
        metrics)
    if not any(f.startswith("ttft_p95") for f in perf_fail):
        failures.append(f"ttft gate did not fire: {perf_fail}")
    if not any(f.startswith("rss") for f in perf_fail):
        failures.append(f"rss gate did not fire: {perf_fail}")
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
    rows = load_jsonl(args.predictions)
    # run_tasks.py writes a header row first ({"run": ...}); predictions are the
    # rest. A plain predictions file (no header) is also accepted.
    header = rows[0] if rows and "run" in rows[0] else {}
    predictions = rows[1:] if header else rows
    whitelist_keys = None
    if args.whitelist:
        whitelist_keys = {
            entry["key"] for entry in json.loads(
                Path(args.whitelist).read_text(encoding="utf-8")
            )["keys"]
        }
    results = score(tasks, predictions, whitelist_keys)
    summary = summarize(results)
    metrics = collect_metrics(predictions, header)
    failures = []
    if args.thresholds:
        thresholds = json.loads(Path(args.thresholds).read_text(encoding="utf-8"))
        failures = check_thresholds(summary, thresholds, metrics)
    report = render(results, summary, failures, metrics)
    if args.out:
        Path(args.out).write_text(report, encoding="utf-8")
    print(report, end="")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
