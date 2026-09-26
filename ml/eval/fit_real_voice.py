#!/usr/bin/env python3
"""Count private voice clips. Does not invent a ROC.

Looks in ml/data/voice/{real,clone,tts} for wav or json files.
Each class needs at least 20 files. A short set exits 0 and writes nothing.
"""

from __future__ import annotations

import json
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT / "data" / "voice"
STATUS = Path(__file__).resolve().parents[2] / "internal" / "calibration" / "voice_set.json"
CLASSES = ("real", "clone", "tts")
MIN_PER_CLASS = 20


def counts() -> dict[str, int]:
    found = {}
    for name in CLASSES:
        folder = DATA / name
        if not folder.is_dir():
            found[name] = 0
            continue
        found[name] = len(list(folder.glob("*.wav"))) + len(list(folder.glob("*.json")))
    return found


def ready(found: dict[str, int] | None = None) -> bool:
    found = counts() if found is None else found
    return all(found.get(name, 0) >= MIN_PER_CLASS for name in CLASSES)


def main() -> int:
    found = counts()
    if not ready(found):
        print(f"voice clips short {found}; leaving the voice eval set unchanged")
        return 0
    total = sum(found.values())
    STATUS.write_text(
        json.dumps(
            {
                "label_source": "real_voice",
                "n_samples": total,
                "counts": found,
                "calibrated_on": date.today().isoformat(),
                "note": "File counts only. This is not a voice ROC.",
            },
            indent=2,
        )
        + "\n",
        encoding="utf-8",
    )
    print(f"wrote {STATUS} n_samples={total}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
