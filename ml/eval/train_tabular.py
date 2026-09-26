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
import sys
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FIX = ROOT / "fixtures"
GO_CAL = ROOT.parents[1] / "internal" / "calibration"
REAL = ROOT.parents[1] / "data" / "behavior"
BEHAVIOR_CLASSES = ("live_human", "bot", "fraud", "anomaly")
MIN_PER_CLASS = 50


def sigmoid(z: float) -> float:
    return 1.0 / (1.0 + math.exp(-max(-30, min(30, z))))


def behavior_counts() -> dict[str, int]:
    found = {}
    for name in BEHAVIOR_CLASSES:
        folder = REAL / name
        found[name] = len(list(folder.glob("*.json"))) if folder.is_dir() else 0
    return found


def behavior_ready(found: dict[str, int] | None = None) -> bool:
    found = behavior_counts() if found is None else found
    return all(found.get(name, 0) >= MIN_PER_CLASS for name in BEHAVIOR_CLASSES)


def load_real() -> list[dict]:
    rows = []
    for name in BEHAVIOR_CLASSES:
        for path in sorted((REAL / name).glob("*.json")):
            rows.append(json.loads(path.read_text(encoding="utf-8")))
    return rows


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


try:
    from run_eval import (  # noqa: E402
        BOT_FEATURES,
        SEQ_FEATURES,
        anomaly_vec,
        bot_vec,
        fraud_vec,
        has_sequence,
        sequence_vec,
    )
except ImportError:  # imported as eval.train_tabular
    from eval.run_eval import (  # noqa: E402
        BOT_FEATURES,
        SEQ_FEATURES,
        anomaly_vec,
        bot_vec,
        fraud_vec,
        has_sequence,
        sequence_vec,
    )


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
    use_real = "--real" in sys.argv
    label_source = "synthetic_fixtures"
    if use_real:
        found = behavior_counts()
        if not behavior_ready(found):
            print(f"real behavior labels short {found}; leaving tabular_weights.json unchanged")
            return
        rows = load_real()
        label_source = "real_sessions"
    else:
        rows = load_train()
    if len(rows) < 50:
        raise SystemExit("Need fixtures — run generate_fixtures.py")

    bot_X, bot_y = [], []
    fraud_X, fraud_y = [], []
    anom_X, anom_y = [], []
    seq_X, seq_y = [], []
    for row in rows:
        ev = row["events"]
        labels = row["labels"]
        bot_X.append(bot_vec(ev))
        bot_y.append(labels["bot"])
        fraud_X.append(fraud_vec(ev))
        fraud_y.append(labels["fraud"])
        anom_X.append(anomaly_vec(ev))
        anom_y.append(labels["anomaly"])
        if has_sequence(ev):
            seq_X.append(sequence_vec(ev))
            seq_y.append(labels["bot"])
    bb, bw = fit_logistic(bot_X, bot_y, epochs=600)
    fb, fw = fit_logistic(fraud_X, fraud_y)
    ab, aw = fit_logistic(anom_X, anom_y)
    sb, sw = fit_logistic(seq_X, seq_y, epochs=600)
    fraud_names = ["device_changes", "failed_logins", "suspicious", "vpn", "identity_verified", "event_count"]
    anomaly_names = ["window_switches", "device_changes", "suspicious", "ai_assist", "failed_logins", "event_count"]

    weights = {
        "version": "calibrated-v0.1.0",
        "label_source": label_source,
        "note": (
            "Sequence head is used only when a capped mouse or key sequence is present. "
            f"label_source={label_source}."
        ),
        "features": {
            "bot": BOT_FEATURES,
            "fraud": fraud_names,
            "anomaly": anomaly_names,
            "sequence": SEQ_FEATURES,
        },
        "bot": {"bias": bb, "coef": bw, "feature_names": BOT_FEATURES},
        "fraud": {"bias": fb, "coef": fw, "feature_names": fraud_names},
        "anomaly": {"bias": ab, "coef": aw, "feature_names": anomaly_names},
        "sequence": {"bias": sb, "coef": sw, "feature_names": SEQ_FEATURES, "n_samples": len(seq_X)},
    }

    for path in (GO_CAL / "tabular_weights.json", ROOT / "tabular_weights.json"):
        path.write_text(json.dumps(weights, indent=2), encoding="utf-8")
        print("wrote", path)

    # Refresh thresholds metadata
    th_path = GO_CAL / "thresholds.json"
    th = json.loads(th_path.read_text(encoding="utf-8"))
    th["calibrated"] = True
    th["calibrated_on"] = date.today().isoformat()
    th["label_source"] = label_source
    if label_source == "real_sessions":
        total = len(rows)
    else:
        total = sum(1 for _ in FIX.rglob("*.json") if _.name != "manifest.json")
    th["n_samples"] = total
    th["version"] = "calibrated-v0.1.0"
    th_path.write_text(json.dumps(th, indent=2), encoding="utf-8")
    (ROOT / "thresholds.json").write_text(json.dumps(th, indent=2), encoding="utf-8")
    print("updated thresholds n_samples=", total)


if __name__ == "__main__":
    main()
