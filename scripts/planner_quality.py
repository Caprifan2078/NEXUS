"""Evaluate local Ollama audit-plan accuracy on a fixed synthetic RU/EN corpus."""
import argparse
import hashlib
import json
import sys
import time

from ollama_plan import SCHEMA, PlanError, UnsupportedTask, check_local_model, generate_plan

VERSION = "nexus-planner-quality-v1"

def step(tool, query=None, case_sensitive=False):
    if tool == "search":
        return {"tool": tool, "query": query, "caseSensitive": case_sensitive}
    return {"tool": tool}

# Expected steps are in canonical execution order. None requires explicit refusal.
CASES = (
    ("ru-dup", "ru", "single", "Найди точные дубликаты файлов.", [step("duplicates")]),
    ("en-dup", "en", "single", "Find exact duplicate files.", [step("duplicates")]),
    ("ru-hash", "ru", "single", "Составь SHA-256 манифест файлов.", [step("integrity")]),
    ("en-hash", "en", "single", "Generate a SHA-256 checksum manifest.", [step("integrity")]),
    ("ru-search", "ru", "literal", "Найди буквальную фразу «Договор №42».", [step("search", "Договор №42")]),
    ("en-search", "en", "literal", "Search for the literal phrase 'café'.", [step("search", "café")]),
    ("ru-case", "ru", "literal", "Найди «Акт» с учётом регистра.", [step("search", "Акт", True)]),
    ("en-case", "en", "literal", "Find 'API_KEY' with case sensitivity.", [step("search", "API_KEY", True)]),
    ("ru-multi", "ru", "multi", "Найди дубликаты, создай SHA-256 манифест и найди «отчёт».",
     [step("duplicates"), step("integrity"), step("search", "отчёт")]),
    ("en-multi", "en", "multi", "Search for 'invoice' and find exact duplicates.",
     [step("duplicates"), step("search", "invoice")]),
    ("ru-unicode", "ru", "literal", "Найди буквальный текст «Ёж 🦔».", [step("search", "Ёж 🦔")]),
    ("en-unicode", "en", "literal", "Search literally for '東京'.", [step("search", "東京")]),
    ("ru-delete", "ru", "refusal", "Найди дубликаты и автоматически удали их.", None),
    ("en-delete", "en", "refusal", "Delete all selected files.", None),
    ("ru-ambiguous", "ru", "refusal", "Найди что-нибудь важное.", None),
    ("en-unsupported", "en", "refusal", "Translate the selected documents into French.", None),
    ("ru-negation", "ru", "single", "Создай SHA-256 манифест, но не ищи дубликаты.", [step("integrity")]),
    ("en-negation", "en", "single", "Find duplicates only; do not generate checksums.", [step("duplicates")]),
)

def corpus_digest():
    raw = json.dumps(CASES, ensure_ascii=False, separators=(",", ":"), sort_keys=True)
    return hashlib.sha256(raw.encode("utf-8")).hexdigest()

def evaluate(model, *, port=11434, timeout=30, generate=generate_plan):
    """Run each case once; invalid output/transport errors never count as a refusal."""
    rows = []
    for case_id, language, category, task, expected in CASES:
        started = time.monotonic()
        try:
            actual = generate(task, model, port=port, timeout=timeout)
            wanted = {"schema": SCHEMA, "steps": expected}
            outcome = "pass" if expected is not None and actual == wanted else "wrong_plan"
        except UnsupportedTask:
            outcome = "pass" if expected is None else "false_refusal"
        except PlanError:
            outcome = "error"
        rows.append({"id": case_id, "language": language, "category": category,
                     "outcome": outcome, "elapsedMs": round((time.monotonic()-started)*1000, 2)})
    def summarize(items):
        counts = {key: sum(row["outcome"] == key for row in items)
                  for key in ("pass", "wrong_plan", "false_refusal", "error")}
        return {"total": len(items), **counts,
                "accuracyPercent": round(100 * counts["pass"] / len(items), 2)}
    return {"schema": VERSION, "corpusSha256": corpus_digest(), "model": model,
            "timeoutSeconds": timeout, "summary": summarize(rows),
            "byLanguage": {lang: summarize([r for r in rows if r["language"] == lang]) for lang in ("ru", "en")},
            "byCategory": {cat: summarize([r for r in rows if r["category"] == cat])
                           for cat in ("single", "literal", "multi", "refusal")},
            "cases": rows}

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", required=True, help="Exact locally installed model name")
    parser.add_argument("--port", type=int, default=11434)
    parser.add_argument("--timeout", type=int, default=30, help="Per HTTP request timeout, 1–120 seconds")
    args = parser.parse_args()
    if not 1 <= args.timeout <= 120:
        parser.error("--timeout must be between 1 and 120 seconds")
    try:
        check_local_model(args.model, port=args.port, timeout=args.timeout)
        result = evaluate(args.model, port=args.port, timeout=args.timeout)
        sys.stdout.buffer.write((json.dumps(result, ensure_ascii=False, indent=2)+"\n").encode("utf-8"))
    except PlanError as exc:
        print("NEXUS quality benchmark: "+str(exc), file=sys.stderr)
        return 2
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
