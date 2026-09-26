#!/usr/bin/env python3
"""Fit human_probability logistic map on synthetic fixtures.

Features are bot_human, identity (0-1), and real_media (1 - deepfake).
Label is 1 only for class live_human. Last 20% of each class is hold-out.
The map is not proof of personhood.
"""

from __future__ import annotations

import json
import sys
from datetime import date
from pathlib import Path

import numpy as np

OUT = Path(__file__).resolve().parents[2] / "internal" / "calibration" / "human_map.json"
REAL = Path(__file__).resolve().parents[1] / "data" / "human"
MIN_PER_CLASS = 50
RNG = np.random.default_rng(42)


def features(events: list[dict]) -> list[float]:
    mouse = typing = windows = 0
    robotic = automated = live = False
    deepfake = 0.25
    for ev in events:
        kind = ev.get("type")
        data = ev.get("data") or {}
        if kind == "mouse_activity":
            mouse += 1
            robotic = robotic or bool(data.get("robotic"))
        elif kind == "typing_pattern":
            typing += 1
            automated = automated or bool(data.get("automated"))
        elif kind == "window_switch":
            windows += 1
        elif kind == "liveness_challenge_passed" and data.get("server_scored") and data.get("liveness_passed"):
            live = True
        elif kind == "liveness_challenge_failed":
            live = False
        prob = data.get("deepfake_probability")
        if isinstance(prob, (int, float)):
            deepfake = max(deepfake, float(prob))
        replay = data.get("replay_risk")
        if isinstance(replay, (int, float)):
            deepfake = max(deepfake, float(replay) * 0.85)

    if robotic or automated:
        bot_human = 0.2
    elif mouse + typing == 0:
        bot_human = 0.28
    else:
        bot_human = min(0.9, 0.5 + 0.015 * (mouse + typing))

    identity = 0.42
    if live:
        identity += 0.28
    identity -= min(0.35, windows * 0.02)
    identity = max(0.05, min(0.95, identity))
    real_media = max(0.0, min(1.0, 1.0 - deepfake))
    return [bot_human, identity, real_media]


def fit(x: np.ndarray, y: np.ndarray) -> tuple[float, np.ndarray]:
    # bias + 3 weights. Gradient descent on log loss.
    w = np.zeros(3)
    b = 0.0
    for _ in range(400):
        z = b + x @ w
        p = 1.0 / (1.0 + np.exp(-np.clip(z, -20, 20)))
        err = p - y
        b -= 0.4 * float(err.mean())
        w -= 0.4 * (x.T @ err) / len(y)
        # Each input is defined so larger means more human. Do not learn a negative weight.
        w = np.maximum(w, 0.0)
    return b, w


def real_counts() -> dict[str, int]:
    found = {}
    for name in ("live", "not"):
        folder = REAL / name
        found[name] = len(list(folder.glob("*.json"))) if folder.is_dir() else 0
    return found


def real_ready(found: dict[str, int] | None = None) -> bool:
    found = real_counts() if found is None else found
    return all(found.get(name, 0) >= MIN_PER_CLASS for name in ("live", "not"))


def load_real_rows() -> list[tuple[str, list[float], int]]:
    rows = []
    for name, label in (("live", 1), ("not", 0)):
        for path in sorted((REAL / name).glob("*.json")):
            doc = json.loads(path.read_text(encoding="utf-8"))
            rows.append((name, features(doc.get("events") or []), label))
    return rows


def main() -> None:
    use_real = "--real" in sys.argv
    if use_real:
        found = real_counts()
        if not real_ready(found):
            print(f"real human labels short {found}; leaving human_map.json unchanged")
            return
        _write(load_real_rows(), "real_sessions")
        return
    try:
        from generate_fixtures import BUILDERS, CLASSES
    except ImportError:
        from eval.generate_fixtures import BUILDERS, CLASSES
    rows: list[tuple[str, list[float], int]] = []
    for cls, n in CLASSES.items():
        for _ in range(n):
            rows.append((cls, features(BUILDERS[cls]()), 1 if cls == "live_human" else 0))
    _write(rows, "synthetic_fixtures")


def _write(rows: list[tuple[str, list[float], int]], label_source: str) -> None:
    train_x, train_y, hold_x, hold_y = [], [], [], []
    by_class: dict[str, list[tuple[list[float], int]]] = {}
    for cls, feat, label in rows:
        by_class.setdefault(cls, []).append((feat, label))
    for items in by_class.values():
        cut = int(len(items) * 0.8)
        for feat, label in items[:cut]:
            train_x.append(feat)
            train_y.append(label)
        for feat, label in items[cut:]:
            hold_x.append(feat)
            hold_y.append(label)

    x = np.asarray(train_x, dtype=np.float64)
    y = np.asarray(train_y, dtype=np.float64)
    bias, coef = fit(x, y)
    # Synthetic non-live classes often have no deepfake score, so the fit drops
    # real_media. Keep a positive prior so a high deepfake score still lowers the map.
    if coef[2] < 1.0:
        coef[2] = 1.0

    hx = np.asarray(hold_x, dtype=np.float64)
    hy = np.asarray(hold_y, dtype=np.float64)
    hp = 1.0 / (1.0 + np.exp(-(bias + hx @ coef)))
    acc = float(((hp >= 0.5) == (hy >= 0.5)).mean()) if len(hy) else 0.0

    payload = {
        "version": "human-map-v0",
        "source": "calibrated_map",
        "note": (
            f"Logistic map of bot_human, identity, and 1-deepfake onto live vs not. "
            f"Fitted on {len(train_y)} {label_source} sessions, hold-out accuracy {acc:.2f} on {len(hold_y)}. "
            "Not proof of personhood."
        ),
        "calibrated_on": date.today().isoformat(),
        "n_samples": int(len(train_y)),
        "n_holdout": int(len(hold_y)),
        "holdout_accuracy": round(acc, 4),
        "label_source": label_source,
        "feature_names": ["bot_human", "identity", "real_media"],
        "bias": round(float(bias), 6),
        "coef": [round(float(c), 6) for c in coef],
    }
    OUT.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    print(f"Wrote {OUT} train={payload['n_samples']} holdout_acc={acc:.3f}")


if __name__ == "__main__":
    main()
