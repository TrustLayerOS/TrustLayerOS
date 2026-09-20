#!/usr/bin/env python3
"""Evaluate detectors against labeled fixtures (Track A M1/M2).

Usage:
  python generate_fixtures.py
  python run_eval.py              # write reports/ + check budgets
  python run_eval.py --ci         # exit 1 on budget regression

Hold-out: last 20% of each class used for the published report.
Train split is used by train_tabular.py only.
"""

from __future__ import annotations

import argparse
import json
import math
import sys
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FIX = ROOT / "fixtures"
REPORTS = ROOT / "reports"
BUDGETS = ROOT / "budgets.json"
THRESHOLDS = ROOT / "thresholds.json"
GO_THRESHOLDS = ROOT.parents[1] / "internal" / "calibration" / "thresholds.json"

# Mirror Go sigmoid + weights for offline scoring without the API.
sys.path.insert(0, str(ROOT.parents[1] / "internal" / "calibration"))


def load_weights() -> dict:
    p = ROOT.parents[1] / "internal" / "calibration" / "tabular_weights.json"
    return json.loads(p.read_text(encoding="utf-8"))


def sigmoid(z: float) -> float:
    if z > 30:
        return 1.0
    if z < -30:
        return 0.0
    return 1.0 / (1.0 + math.exp(-z))


def predict(model: dict, x: list[float]) -> float:
    z = float(model["bias"])
    for w, xi in zip(model["coef"], x):
        z += float(w) * float(xi)
    return sigmoid(z)


def bot_vec(events: list[dict]) -> list[float]:
    mouse = typing = robotic = auto_t = automation = 0.0
    cadence = velocity = 0.5
    for ev in events:
        t = ev.get("type")
        d = ev.get("data") or {}
        if t == "mouse_activity":
            mouse += 1
            if d.get("robotic"):
                robotic = 1
            if isinstance(d.get("velocity_variance"), (int, float)):
                velocity = float(d["velocity_variance"])
        elif t == "typing_pattern":
            typing += 1
            if d.get("automated"):
                auto_t = 1
            if isinstance(d.get("cadence_variance"), (int, float)):
                cadence = float(d["cadence_variance"])
        elif t == "suspicious_activity" and d.get("automation_framework"):
            automation = 1
    no_i = 1.0 if mouse == 0 and typing == 0 and events else 0.0
    return [mouse, typing, robotic, auto_t, automation, cadence, velocity, float(len(events)), no_i]


def fraud_vec(events: list[dict]) -> list[float]:
    dc = failed = sus = vpn = ident = 0.0
    for ev in events:
        t = ev.get("type")
        d = ev.get("data") or {}
        if t == "device_change":
            dc += 1
        elif t == "login_attempt" and d.get("failed"):
            failed += 1
        elif t == "suspicious_activity":
            sus += 1
        elif t == "identity_verified":
            ident = 1
        if d.get("vpn_detected"):
            vpn = 1
    return [dc, failed, sus, vpn, ident, float(len(events))]


def anomaly_vec(events: list[dict]) -> list[float]:
    w = dc = sus = ai = failed = 0.0
    for ev in events:
        t = ev.get("type")
        d = ev.get("data") or {}
        if t == "window_switch":
            w += 1
        elif t == "device_change":
            dc += 1
        elif t == "suspicious_activity":
            sus += 1
        elif t == "ai_assistance_signal":
            ai += 1
        elif t == "login_attempt" and d.get("failed"):
            failed += 1
    return [w, dc, sus, ai, failed, float(len(events))]


def media_scores(events: list[dict]) -> dict[str, float]:
    deepfake = replay = clone = 0.0
    liveness_fail = 0.0
    for ev in events:
        d = ev.get("data") or {}
        if "deepfake_probability" in d:
            deepfake = max(deepfake, float(d["deepfake_probability"]))
        if "replay_risk" in d:
            replay = max(replay, float(d["replay_risk"]))
        if "clone_probability" in d:
            clone = max(clone, float(d["clone_probability"]))
        if d.get("liveness_passed") is False or ev.get("type") == "liveness_challenge_failed":
            liveness_fail = 1.0
    return {
        "deepfake": max(deepfake, replay * 0.85, clone * 0.9),
        "liveness_fail": liveness_fail,
        "voice_clone": clone,
    }


def load_fixtures(holdout: bool) -> list[dict]:
    rows = []
    for cls_dir in sorted(FIX.iterdir()):
        if not cls_dir.is_dir():
            continue
        files = sorted(cls_dir.glob("*.json"))
        n = len(files)
        cut = int(n * 0.8)
        chosen = files[cut:] if holdout else files[:cut]
        for f in chosen:
            rows.append(json.loads(f.read_text(encoding="utf-8")))
    return rows


def binary_metrics(y_true: list[int], y_score: list[float], thr: float) -> dict:
    tp = fp = tn = fn = 0
    for yt, ys in zip(y_true, y_score):
        pred = 1 if ys >= thr else 0
        if pred == 1 and yt == 1:
            tp += 1
        elif pred == 1 and yt == 0:
            fp += 1
        elif pred == 0 and yt == 0:
            tn += 1
        else:
            fn += 1
    prec = tp / (tp + fp) if (tp + fp) else 0.0
    rec = tp / (tp + fn) if (tp + fn) else 0.0
    fpr = fp / (fp + tn) if (fp + tn) else 0.0
    fnr = fn / (fn + tp) if (fn + tp) else 0.0
    f1 = 2 * prec * rec / (prec + rec) if (prec + rec) else 0.0
    return {
        "precision": round(prec, 4),
        "recall": round(rec, 4),
        "f1": round(f1, 4),
        "fpr": round(fpr, 4),
        "fnr": round(fnr, 4),
        "support_pos": sum(y_true),
        "support_neg": len(y_true) - sum(y_true),
        "threshold": thr,
    }


def evaluate(holdout: bool = True) -> dict:
    weights = load_weights()
    th = json.loads(THRESHOLDS.read_text(encoding="utf-8")) if THRESHOLDS.exists() else json.loads(GO_THRESHOLDS.read_text(encoding="utf-8"))
    rows = load_fixtures(holdout=holdout)
    if not rows:
        raise SystemExit("No fixtures — run generate_fixtures.py first")

    series = {
        "deepfake": ([], []),
        "bot": ([], []),
        "fraud": ([], []),
        "anomaly": ([], []),
        "liveness_fail": ([], []),
        "voice_clone": ([], []),
    }
    for row in rows:
        labels = row["labels"]
        ev = row["events"]
        media = media_scores(ev)
        series["deepfake"][0].append(labels["deepfake"])
        series["deepfake"][1].append(media["deepfake"])
        series["liveness_fail"][0].append(labels["liveness_fail"])
        series["liveness_fail"][1].append(media["liveness_fail"])
        series["voice_clone"][0].append(labels["voice_clone"])
        series["voice_clone"][1].append(media["voice_clone"])
        series["bot"][0].append(labels["bot"])
        series["bot"][1].append(predict(weights["bot"], bot_vec(ev)))
        series["fraud"][0].append(labels["fraud"])
        series["fraud"][1].append(predict(weights["fraud"], fraud_vec(ev)))
        series["anomaly"][0].append(labels["anomaly"])
        series["anomaly"][1].append(predict(weights["anomaly"], anomaly_vec(ev)))

    thr_map = {
        "deepfake": th.get("deepfake_block", 0.6),
        "bot": th.get("bot_is_bot", 0.55),
        "fraud": th.get("fraud_block", 0.6),
        "anomaly": th.get("anomaly_flag", 0.4),
        "liveness_fail": 0.5,
        "voice_clone": th.get("voice_clone_high", 0.35),
    }
    report = {
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "holdout": holdout,
        "n_samples": len(rows),
        "detectors": {},
        "thresholds_version": th.get("version"),
    }
    for name, (yt, ys) in series.items():
        report["detectors"][name] = binary_metrics(yt, ys, thr_map[name])
    return report


def check_budgets(report: dict) -> list[str]:
    budgets = json.loads(BUDGETS.read_text(encoding="utf-8"))
    failures = []
    for name, lim in budgets.get("max_fnr", {}).items():
        got = report["detectors"].get(name, {}).get("fnr", 1)
        if got > lim:
            failures.append(f"{name} FNR {got} > budget {lim}")
    for name, lim in budgets.get("max_fpr", {}).items():
        got = report["detectors"].get(name, {}).get("fpr", 1)
        if got > lim:
            failures.append(f"{name} FPR {got} > budget {lim}")
    return failures


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--ci", action="store_true", help="fail on budget regression")
    ap.add_argument("--train-split", action="store_true", help="eval on train split instead of hold-out")
    args = ap.parse_args()

    REPORTS.mkdir(parents=True, exist_ok=True)
    report = evaluate(holdout=not args.train_split)
    out = REPORTS / "latest.json"
    out.write_text(json.dumps(report, indent=2), encoding="utf-8")
    dated = REPORTS / f"report-{datetime.now(timezone.utc).strftime('%Y%m%d')}.json"
    dated.write_text(json.dumps(report, indent=2), encoding="utf-8")

    # One-page text summary
    lines = [
        f"TrustLayer eval report — n={report['n_samples']} holdout={report['holdout']}",
        f"generated {report['generated_at']}",
        "",
    ]
    for name, m in report["detectors"].items():
        lines.append(
            f"{name:14} P={m['precision']:.3f} R={m['recall']:.3f} F1={m['f1']:.3f} "
            f"FPR={m['fpr']:.3f} FNR={m['fnr']:.3f} thr={m['threshold']}"
        )
    summary = REPORTS / "latest.txt"
    summary.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(summary.read_text(encoding="utf-8"))

    fails = check_budgets(report)
    if fails:
        print("BUDGET FAILURES:")
        for f in fails:
            print(" -", f)
        if args.ci:
            sys.exit(1)
    else:
        print("All budgets OK.")


if __name__ == "__main__":
    main()
