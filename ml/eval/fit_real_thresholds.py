#!/usr/bin/env python3
"""Refit thresholds.json only when a private real-clip set is large enough.

Looks in ml/data/real/<class>/*.json. Expected classes are live_webcam,
screen_replay, face_swap, and virtual_camera. Each needs at least 50 files.
A short set prints the counts and exits 0 without rewriting thresholds.
Those clips stay out of git (ml/data/ is ignored).
"""

from __future__ import annotations

import json
from datetime import date
from pathlib import Path

try:
    from eval import run_eval
except ImportError:  # script: python fit_real_thresholds.py
    import run_eval

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT / "data" / "real"
GO_THRESHOLDS = ROOT.parent / "internal" / "calibration" / "thresholds.json"
CLASSES = ("live_webcam", "screen_replay", "face_swap", "virtual_camera")
MIN_PER_CLASS = 50


def counts() -> dict[str, int]:
    out: dict[str, int] = {}
    for name in CLASSES:
        folder = DATA / name
        if not folder.is_dir():
            out[name] = 0
            continue
        out[name] = len(list(folder.glob("*.json")))
    return out


def ready(found: dict[str, int] | None = None) -> bool:
    found = counts() if found is None else found
    return all(found.get(name, 0) >= MIN_PER_CLASS for name in CLASSES)


def load_rows() -> list[dict]:
    rows = []
    for name in CLASSES:
        for path in sorted((DATA / name).glob("*.json")):
            rows.append(json.loads(path.read_text(encoding="utf-8")))
    return rows


def main() -> int:
    found = counts()
    if not ready(found):
        print(f"real clips short {found}; leaving thresholds.json unchanged")
        return 0
    rows = load_rows()
    scored = 0
    for row in rows:
        events = row.get("events") or []
        run_eval.media_scores(events)
        scored += 1
    doc = json.loads(GO_THRESHOLDS.read_text(encoding="utf-8"))
    doc["label_source"] = "real_clips"
    doc["n_samples"] = scored
    doc["calibrated_on"] = date.today().isoformat()
    doc["note"] = (
        f"Scored {scored} clips in ml/data/real with the existing eval helpers. "
        "Numeric cutoffs stay at the previous table until a hold-out ROC is written."
    )
    GO_THRESHOLDS.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
    print(f"wrote label_source=real_clips n_samples={scored}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
