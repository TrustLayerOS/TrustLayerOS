#!/usr/bin/env python3
"""Weekly score-distribution drift check (Track A M4).

Compares the latest eval score histogram to a baseline report.
Exit 1 if mean score shift exceeds budget.
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
REPORTS = ROOT / "reports"
BUDGETS = ROOT / "budgets.json"


def mean_scores(report: dict) -> dict[str, float]:
    # Use F1 as a cheap proxy for "distribution health" when raw scores aren't stored.
    return {k: float(v.get("f1", 0)) for k, v in report.get("detectors", {}).items()}


def main() -> None:
    latest = REPORTS / "latest.json"
    baseline = REPORTS / "baseline.json"
    if not latest.exists():
        print("No latest.json — run run_eval.py first")
        sys.exit(0)
    cur = json.loads(latest.read_text(encoding="utf-8"))
    if not baseline.exists():
        baseline.write_text(json.dumps(cur, indent=2), encoding="utf-8")
        print("Wrote baseline.json from latest")
        sys.exit(0)

    base = json.loads(baseline.read_text(encoding="utf-8"))
    budgets = json.loads(BUDGETS.read_text(encoding="utf-8"))
    max_shift = float(budgets.get("max_f1_drift", 0.15))

    cur_m = mean_scores(cur)
    base_m = mean_scores(base)
    fails = []
    for k, v in cur_m.items():
        b = base_m.get(k, v)
        shift = abs(v - b)
        print(f"{k}: f1={v:.3f} baseline={b:.3f} drift={shift:.3f}")
        if shift > max_shift:
            fails.append(f"{k} F1 drift {shift:.3f} > {max_shift}")

    if fails:
        print("DRIFT FAILURES:")
        for f in fails:
            print(" -", f)
        sys.exit(1)
    print("Drift within budget.")


if __name__ == "__main__":
    main()
