"""Evaluate NEXUS plan selection on a fixed synthetic bilingual corpus.

No plans are executed. Real inference is opt-in via explicit model names.
"""
import argparse
import hashlib
import json
import statistics
import sys
import time
from collections import Counter
from pathlib import Path

import ollama_plan as planner

CORPUS = Path(__file__).with_name("planner_benchmark_cases.json")

def load_cases(path=CORPUS):
    with Path(path).open("rb") as f:
        raw = f.read(128 * 1024 + 1)
    if len(raw) > 128 * 1024:
        raise ValueError("Corpus too large")
    obj = planner.strict_json(raw.decode("utf-8"))
    if type(obj) is not dict or set(obj) != {"schema", "cases"} or obj["schema"] != "nexus-planner-benchmark-cases-v1":
        raise ValueError("Invalid corpus schema")
    cases = obj["cases"]
    if type(cases) is not list or not 1 <= len(cases) <= 200:
        raise ValueError("Invalid corpus size")
    ids, tasks = set(), set()
    for c in cases:
        if type(c) is not dict or set(c) != {"id", "language", "category", "task", "expected"}:
            raise ValueError("Invalid case")
        if any(type(c[k]) is not str or not c[k].strip() for k in ("id", "language", "category", "task")):
            raise ValueError("Invalid case metadata")
        if c["id"] in ids or c["task"] in tasks or c["language"] not in ("ru", "en"):
            raise ValueError("Duplicate case or invalid language")
        ids.add(c["id"])
        tasks.add(c["task"])
        if len(c["task"].encode("utf-8")) > planner.MAX_TASK or "\0" in c["task"]:
            raise ValueError("Invalid task")
        if type(c["expected"]) is not list:
            raise ValueError("Invalid expected plan")
        if c["expected"]:
            c["expected"] = planner.normalize_plan(json.dumps({"schema": planner.SCHEMA, "steps": c["expected"]}))["steps"]
    return cases, hashlib.sha256(raw).hexdigest()

def assess_case(case, model, *, generate=planner.generate_plan, port=11434, timeout=120):
    expected = case["expected"]
    start = time.perf_counter()
    actual = None
    try:
        # Revalidate at the evaluation boundary as well.
        result = generate(case["task"], model, port=port, timeout=timeout)
        actual = planner.normalize_plan(json.dumps(result, ensure_ascii=False))["steps"]
        if not expected:
            outcome = "false_accept"
        elif actual == expected:
            outcome = "exact"
        elif [s["tool"] for s in actual] == [s["tool"] for s in expected]:
            outcome = "wrong_parameters"
        else:
            outcome = "wrong_tools"
    except planner.UnsupportedTask:
        outcome = "false_refusal" if expected else "correct_refusal"
    except planner.PlanError:
        outcome = "error"
    return {"id":case["id"], "language":case["language"], "category":case["category"],
            "supported":bool(expected), "outcome":outcome,
            "elapsed_ms":round((time.perf_counter()-start)*1000, 3)}

def summarize(rows):
    counts = Counter(r["outcome"] for r in rows)
    positive = sum(r["supported"] for r in rows)
    negative = len(rows)-positive
    def rate(n,d):
        return round(n/d, 6) if d else None
    times = sorted(r["elapsed_ms"] for r in rows)
    return {
        "cases":len(rows), "supported":positive, "unsupported":negative,
        "counts":dict(sorted(counts.items())),
        "exact_supported_rate":rate(counts["exact"],positive),
        "correct_refusal_rate":rate(counts["correct_refusal"],negative),
        "false_accept_rate":rate(counts["false_accept"],negative),
        "overall_correct_rate":rate(counts["exact"]+counts["correct_refusal"],len(rows)),
        "error_rate":rate(counts["error"],len(rows)),
        "median_ms":round(statistics.median(times),3) if times else None,
    }

def evaluate(cases, model, *, generate=planner.generate_plan, port=11434, timeout=120, progress=None):
    rows = []
    for case in cases:
        row = assess_case(case, model, generate=generate, port=port, timeout=timeout)
        rows.append(row)
        if progress:
            progress(row)
    return {"model":model, "overall":summarize(rows),
            "by_language":{lang:summarize([r for r in rows if r["language"]==lang]) for lang in sorted({r["language"] for r in rows})},
            "by_category":{cat:summarize([r for r in rows if r["category"]==cat]) for cat in sorted({r["category"] for r in rows})},
            "rows":rows}

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", action="append", required=True, help="Exact installed local model; repeat up to four times")
    parser.add_argument("--port", type=int, default=11434)
    parser.add_argument("--timeout", type=int, default=120)
    args = parser.parse_args()
    if not 1 <= len(args.model) <= 4 or len(set(args.model)) != len(args.model):
        parser.error("Choose one to four distinct model names")
    if not 1 <= args.port <= 65535 or not 1 <= args.timeout <= 600:
        parser.error("Invalid port or socket timeout")
    try:
        cases, digest = load_cases()
        results = []
        for model in args.model:
            print("Evaluating " + model, file=sys.stderr)
            # Fail fast for unreachable or unavailable model before 48 repeated requests.
            metadata = planner.check_local_model(model, port=args.port, timeout=args.timeout)
            result = evaluate(cases, model, port=args.port, timeout=args.timeout,
                progress=lambda r: print(r["id"]+" "+r["outcome"], file=sys.stderr))
            final_metadata = planner.check_local_model(model, port=args.port, timeout=args.timeout)
            digest_before, digest_after = metadata.get("digest"), final_metadata.get("digest")
            result["model_digest_before"] = digest_before if isinstance(digest_before,str) else None
            result["model_digest_after"] = digest_after if isinstance(digest_after,str) else None
            result["model_digest_stable"] = digest_before == digest_after if isinstance(digest_before,str) and isinstance(digest_after,str) else None
            results.append(result)
        report = {"schema":"nexus-planner-benchmark-v1", "corpus_sha256":digest,
                  "planner_sha256":hashlib.sha256(Path(planner.__file__).read_bytes()).hexdigest(),
                  "socket_timeout_seconds":args.timeout, "models":results}
        sys.stdout.buffer.write((json.dumps(report,ensure_ascii=False,indent=2)+"\n").encode("utf-8"))
    except (ValueError,OSError) as exc:
        print("Benchmark failed: "+str(exc),file=sys.stderr)
        return 2
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
