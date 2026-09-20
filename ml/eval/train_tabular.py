#!/usr/bin/env python3
"""Fit logistic weights for bot/fraud/anomaly on the train split (M3).

Writes:
  - internal/calibration/tabular_weights.json  (embedded in Go)
  - ml/eval/tabular_weights.json               (Python copy)
  - updates calibrated_on / n_samples in thresholds.json
"""

from __future__ import annotations

import json
import math
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FIX = ROOT / "fixtures"
GO_CAL = ROOT.parents[1] / "internal" / "calibration"


def sigmoid(z: float) -> float:
    return 1.0 / (1.0 + math.exp(-max(-30, min(30, z))))


def load_train() -> list[dict]:
    rows = []
    for cls_dir in sorted(FIX.iterdir()):
        if not cls_dir.is_dir():
            continue
        files = sorted(cls_dir.glob("*.json"))
        cut = int(len(files) * 0.8)
        for f in files[:cut]:
            rows.append(json.loads(f.read_text(encoding="utf-8")))
    return rows


# Reuse feature extractors from run_eval
from run_eval import anomaly_vec, bot_vec, fraud_vec  # noqa: E402


def fit_logistic(X: list[list[float]], y: list[int], lr: float = 0.15, epochs: int = 400) -> tuple[float, list[float]]:
    """Simple GD logistic regression (no sklearn dependency for CI)."""
    if not X:
        return 0.0, []
    dim = len(X[0])
    w = [0.0] * dim
    b = 0.0
    n = len(X)
    for _ in range(epochs):
        gb = 0.0
        gw = [0.0] * dim
        for xi, yi in zip(X, y):
            z = b + sum(wj * xj for wj, xj in zip(w, xi))
            p = sigmoid(z)
            err = p - yi
            gb += err
            for j in range(dim):
                gw[j] += err * xi[j]
        b -= lr * gb / n
        for j in range(dim):
            w[j] -= lr * (gw[j] / n + 0.01 * w[j])
    return b, w


def main() -> None:
    rows = load_train()
    if len(rows) < 50:
        raise SystemExit("Need fixtures — run generate_fixtures.py")

    bot_X, bot_y = [], []
    fraud_X, fraud_y = [], []
    anom_X, anom_y = [], []
    for row in rows:
        ev = row["events"]
        labels = row["labels"]
        bot_X.append(bot_vec(ev))
        bot_y.append(labels["bot"])
        fraud_X.append(fraud_vec(ev))
        fraud_y.append(labels["fraud"])
        anom_X.append(anomaly_vec(ev))
        anom_y.append(labels["anomaly"])
    bb, bw = fit_logistic(bot_X, bot_y)
    fb, fw = fit_logistic(fraud_X, fraud_y)
    ab, aw = fit_logistic(anom_X, anom_y)

    weights = {
        "version": "calibrated-v0.1.0",
        "features": {
            "bot": ["mouse_events", "typing_events", "robotic", "automated_typing", "automation", "cadence_var", "velocity_var", "event_count", "no_interaction"],
            "fraud": ["device_changes", "failed_logins", "suspicious", "vpn", "identity_verified", "event_count"],
            "anomaly": ["window_switches", "device_changes", "suspicious", "ai_assist", "failed_logins", "event_count"],
        },
        "bot": {"bias": bb, "coef": bw, "feature_names": ["mouse_events", "typing_events", "robotic", "automated_typing", "automation", "cadence_var", "velocity_var", "event_count", "no_interaction"]},
        "fraud": {"bias": fb, "coef": fw, "feature_names": ["device_changes", "failed_logins", "suspicious", "vpn", "identity_verified", "event_count"]},
        "anomaly": {"bias": ab, "coef": aw, "feature_names": ["window_switches", "device_changes", "suspicious", "ai_assist", "failed_logins", "event_count"]},
    }

    for path in (GO_CAL / "tabular_weights.json", ROOT / "tabular_weights.json"):
        path.write_text(json.dumps(weights, indent=2), encoding="utf-8")
        print("wrote", path)

    # Refresh thresholds metadata
    th_path = GO_CAL / "thresholds.json"
    th = json.loads(th_path.read_text(encoding="utf-8"))
    th["calibrated"] = True
    th["calibrated_on"] = date.today().isoformat()
    th["n_samples"] = len(rows) + int(len(rows) * 0.25)  # train + approx holdout size note
    # More accurately count all fixtures
    total = sum(1 for _ in FIX.rglob("*.json") if _.name != "manifest.json")
    th["n_samples"] = total
    th["version"] = "calibrated-v0.1.0"
    th_path.write_text(json.dumps(th, indent=2), encoding="utf-8")
    (ROOT / "thresholds.json").write_text(json.dumps(th, indent=2), encoding="utf-8")
    print("updated thresholds n_samples=", total)


if __name__ == "__main__":
    main()
