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


# Keep this order identical to internal/features/features.go BotVector.
BOT_FEATURES = [
    "mouse_events",
    "typing_events",
    "robotic",
    "automated_typing",
    "automation",
    "cadence_var",
    "velocity_var",
    "event_count",
    "no_interaction",
    "webdriver",
    "headless_ua",
    "automation_global",
    "languages_empty",
    "webgl_swiftshader",
    "straight_line",
    "teleport",
    "low_curvature",
    "paste_burst",
    "no_corrections",
    "honeypot",
    "replay_similarity",
    "failed_logins",
    "new_device",
    "scripted_login",
    "seq_uniform",
    "seq_late_wiggle",
    "key_delay_low",
]

SEQ_FEATURES = [
    "seq_uniform",
    "seq_late_wiggle",
    "key_delay_low",
    "straight_line",
    "teleport",
    "paste_burst",
    "no_corrections",
    "honeypot",
    "replay_similarity",
    "webdriver",
    "headless_ua",
    "automation_global",
    "languages_empty",
    "webgl_swiftshader",
]


def _nums(value, cap: int = 32) -> list[float]:
    if not isinstance(value, list):
        return []
    out = []
    for item in value[:cap]:
        if isinstance(item, (int, float)):
            out.append(float(item))
    return out


def _scan(events: list[dict]) -> dict:
    s = {
        "mouse": 0.0,
        "typing": 0.0,
        "robotic": 0.0,
        "auto_t": 0.0,
        "automation": 0.0,
        "cadence": 0.5,
        "velocity": 0.5,
        "webdriver": 0.0,
        "headless": 0.0,
        "auto_global": 0.0,
        "lang_empty": 0.0,
        "swift": 0.0,
        "straight": 0.0,
        "teleport": 0.0,
        "low_curve": 0.0,
        "paste": 0.0,
        "no_correct": 0.0,
        "honeypot": 0.0,
        "replay": 0.0,
        "failed": 0.0,
        "new_device": 0.0,
        "vpn": 0.0,
        "dx": [],
        "delays": [],
    }
    for ev in events:
        t = ev.get("type")
        d = ev.get("data") or {}
        if t == "mouse_activity":
            s["mouse"] += 1
            if d.get("robotic"):
                s["robotic"] = 1
            if isinstance(d.get("velocity_variance"), (int, float)):
                s["velocity"] = float(d["velocity_variance"])
            if isinstance(d.get("straight_line_ratio"), (int, float)):
                s["straight"] = max(s["straight"], float(d["straight_line_ratio"]))
            if isinstance(d.get("curvature"), (int, float)) and float(d["curvature"]) < 0.15:
                s["low_curve"] = 1
            if isinstance(d.get("teleport_gaps"), (int, float)) and float(d["teleport_gaps"]) >= 1:
                s["teleport"] = 1
            if isinstance(d.get("replay_similarity"), (int, float)):
                s["replay"] = max(s["replay"], float(d["replay_similarity"]))
            dx = _nums(d.get("mouse_dx"))
            if len(dx) > len(s["dx"]):
                s["dx"] = dx
        elif t == "typing_pattern":
            s["typing"] += 1
            if d.get("automated"):
                s["auto_t"] = 1
            if isinstance(d.get("cadence_variance"), (int, float)):
                s["cadence"] = float(d["cadence_variance"])
            if d.get("paste_burst"):
                s["paste"] = 1
            if d.get("no_corrections"):
                s["no_correct"] = 1
            delays = _nums(d.get("key_delays"))
            if len(delays) > len(s["delays"]):
                s["delays"] = delays
        elif t == "suspicious_activity":
            if d.get("automation_framework"):
                s["automation"] = 1
            if d.get("honeypot"):
                s["honeypot"] = 1
            if d.get("webdriver"):
                s["webdriver"] = 1
            if d.get("headless_ua"):
                s["headless"] = 1
            if d.get("automation_global"):
                s["auto_global"] = 1
            if d.get("languages_empty"):
                s["lang_empty"] = 1
            if d.get("webgl_swiftshader"):
                s["swift"] = 1
        elif t == "login_attempt" and d.get("failed"):
            s["failed"] += 1
        elif t == "device_change" and d.get("is_new"):
            s["new_device"] += 1
        if d.get("vpn_detected"):
            s["vpn"] = 1
    return s


def _sequence_bits(dx: list[float], delays: list[float]) -> tuple[float, float, float]:
    uniform = late = delay_low = 0.0
    if len(dx) >= 8:
        abs_dx = [abs(v) for v in dx]
        mean = sum(abs_dx) / len(abs_dx)
        var = sum((v - mean) ** 2 for v in abs_dx) / len(abs_dx)
        if var ** 0.5 < 0.35 and mean > 0.4:
            uniform = 1
        half = len(abs_dx) // 2
        early = sum(abs_dx[:half]) / half
        late_mean = sum(abs_dx[half:]) / max(1, len(abs_dx) - half)
        if early < 0.4 and late_mean > 1.5:
            late = 1
    if len(delays) >= 4:
        mean = sum(delays) / len(delays)
        var = sum((v - mean) ** 2 for v in delays) / len(delays)
        if mean > 0 and (var ** 0.5) / mean < 0.08:
            delay_low = 1
    return uniform, late, delay_low


def has_sequence(events: list[dict]) -> bool:
    s = _scan(events)
    return len(s["dx"]) >= 4 or len(s["delays"]) >= 4


def sequence_vec(events: list[dict]) -> list[float]:
    s = _scan(events)
    uniform, late, delay_low = _sequence_bits(s["dx"], s["delays"])
    straight = s["straight"]
    low_note = straight >= 0.85
    _ = low_note
    return [
        uniform,
        late,
        delay_low,
        straight,
        s["teleport"],
        s["paste"],
        s["no_correct"],
        s["honeypot"],
        s["replay"],
        s["webdriver"],
        s["headless"],
        s["auto_global"],
        s["lang_empty"],
        s["swift"],
    ]


def bot_vec(events: list[dict]) -> list[float]:
    s = _scan(events)
    no_i = 1.0 if s["mouse"] == 0 and s["typing"] == 0 and events else 0.0
    uniform, late, delay_low = _sequence_bits(s["dx"], s["delays"])
    low_curve = 1.0 if s["low_curve"] or s["straight"] >= 0.85 else 0.0
    scripted = 1.0 if s["failed"] >= 3 and s["mouse"] == 0 and s["vpn"] == 0 else 0.0
    return [
        s["mouse"],
        s["typing"],
        s["robotic"],
        s["auto_t"],
        s["automation"],
        s["cadence"],
        s["velocity"],
        float(len(events)),
        no_i,
        s["webdriver"],
        s["headless"],
        s["auto_global"],
        s["lang_empty"],
        s["swift"],
        s["straight"],
        s["teleport"],
        low_curve,
        s["paste"],
        s["no_correct"],
        s["honeypot"],
        s["replay"],
        s["failed"],
        s["new_device"],
        scripted,
        uniform,
        late,
        delay_low,
    ]


def score_bot(events: list[dict], session: dict, weights: dict) -> float:
    """Match Go Evaluate: sequence head when a sequence exists, then attack floors."""
    x = bot_vec(events)
    p = predict(weights["bot"], x)
    seq = weights.get("sequence") or {}
    if has_sequence(events) and len(seq.get("coef") or []) == len(SEQ_FEATURES):
        p = predict(seq, sequence_vec(events))
    env = sum(x[9:14])
    if env > 0 or x[4] > 0.5:
        p = max(p, 0.92)
    if x[19] > 0.5:
        p = max(p, 0.90)
    if x[14] >= 0.85 and x[0] > 0:
        p = max(p, 0.85)
    if x[15] > 0.5:
        p = max(p, 0.75)
    if x[17] > 0.5 and x[18] > 0.5:
        p = max(p, 0.80)
    if x[20] >= 0.8:
        p = max(p, 0.88)
    sess_type = (session or {}).get("type")
    if x[23] > 0.5 and sess_type == "authentication":
        p = max(p, 0.82)
    if x[25] > 0.5 and x[0] > 0:
        p = max(p, 0.78)
    return p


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
        series["bot"][1].append(score_bot(ev, row.get("session") or {}, weights))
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


ATTACK_CLASSES = (
    "straight_line",
    "teleport_bot",
    "paste_bot",
    "honeypot_bot",
    "replay_bot",
    "webdriver_busy",
    "late_wiggle",
    "scripted_login",
)


def attack_failures(rows: list[dict], weights: dict, thr: float) -> list[str]:
    """A straight-line bot (and the other attack classes) must not score as human."""
    scores: dict[str, list[float]] = {}
    for row in rows:
        cls = row.get("class")
        if cls not in ATTACK_CLASSES:
            continue
        scores.setdefault(cls, []).append(score_bot(row["events"], row.get("session") or {}, weights))
    failures = []
    for cls, got in scores.items():
        mean = sum(got) / len(got)
        if mean < thr:
            failures.append(f"{cls} mean bot {mean:.3f} < {thr} (would score as human)")
    return failures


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

    holdout_rows = load_fixtures(holdout=not args.train_split)
    attack = attack_failures(holdout_rows, load_weights(), report["detectors"]["bot"]["threshold"])
    fails = check_budgets(report) + attack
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
