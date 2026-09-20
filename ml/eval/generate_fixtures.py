#!/usr/bin/env python3
"""Generate synthetic labeled session fixtures for Track A eval (M1).

Creates ≥50 sessions per class under ml/eval/fixtures/. Hold-out split is
applied in run_eval.py (last 20% of each class).
"""

from __future__ import annotations

import json
import random
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FIX = ROOT / "fixtures"
RNG = random.Random(42)

CLASSES = {
    "live_human": 50,
    "screen_replay": 50,
    "voice_clone": 50,
    "empty_bot": 50,
    "window_switch": 50,
    "fraud_burst": 50,
}


def events_live() -> list[dict]:
    ev = [{"type": "session_started", "data": {}}]
    for _ in range(RNG.randint(8, 20)):
        ev.append(
            {
                "type": "mouse_activity",
                "data": {"velocity_variance": RNG.uniform(0.15, 0.4), "robotic": False},
            }
        )
    for _ in range(RNG.randint(5, 15)):
        ev.append(
            {
                "type": "typing_pattern",
                "data": {"cadence_variance": RNG.uniform(0.08, 0.25), "automated": False},
            }
        )
    ev.append(
        {
            "type": "liveness_challenge_passed",
            "data": {"challenge": "blink", "passed_client": True, "server_scored": True, "liveness_passed": True, "liveness_score": RNG.uniform(0.75, 0.95)},
        }
    )
    ev.append(
        {
            "type": "face_frame",
            "data": {"server_scored": True, "deepfake_probability": RNG.uniform(0.02, 0.18), "replay_risk": RNG.uniform(0.05, 0.2)},
        }
    )
    ev.append(
        {
            "type": "voice_liveness",
            "data": {"server_scored": True, "clone_probability": RNG.uniform(0.05, 0.22), "voice_liveness": RNG.uniform(0.7, 0.95)},
        }
    )
    return ev


def events_replay() -> list[dict]:
    return [
        {"type": "session_started", "data": {}},
        {
            "type": "liveness_challenge_failed",
            "data": {"challenge": "blink", "passed_client": False, "server_scored": True, "liveness_passed": False, "liveness_score": RNG.uniform(0.1, 0.35), "replay_risk": RNG.uniform(0.7, 0.95)},
        },
        {
            "type": "face_frame",
            "data": {"server_scored": True, "deepfake_probability": RNG.uniform(0.55, 0.92), "replay_risk": RNG.uniform(0.65, 0.95)},
        },
    ]


def events_voice() -> list[dict]:
    return [
        {"type": "session_started", "data": {}},
        {
            "type": "voice_liveness",
            "data": {"server_scored": True, "clone_probability": RNG.uniform(0.55, 0.95), "voice_liveness": RNG.uniform(0.1, 0.4)},
        },
        {
            "type": "face_frame",
            "data": {"server_scored": True, "deepfake_probability": RNG.uniform(0.1, 0.35), "replay_risk": 0.2},
        },
    ]


def events_bot() -> list[dict]:
    ev = [{"type": "session_started", "data": {}}]
    for i in range(RNG.randint(6, 12)):
        ev.append({"type": "custom", "data": {"n": i}})
    # Always emit clear automation cues so the class is learnable.
    ev.append({"type": "suspicious_activity", "data": {"automation_framework": True}})
    ev.append({"type": "mouse_activity", "data": {"robotic": True, "velocity_variance": 0.01}})
    ev.append({"type": "typing_pattern", "data": {"automated": True, "cadence_variance": 0.005}})
    return ev


def events_fraud() -> list[dict]:
    ev = [{"type": "session_started", "data": {}}]
    for _ in range(RNG.randint(2, 4)):
        ev.append({"type": "device_change", "data": {"is_new": True}})
    for _ in range(RNG.randint(3, 6)):
        ev.append({"type": "login_attempt", "data": {"failed": True}})
    ev.append({"type": "suspicious_activity", "data": {"vpn_detected": True}})
    ev[-1]["data"]["vpn_detected"] = True
    for e in ev:
        if e["type"] == "login_attempt":
            e["data"]["vpn_detected"] = True
    return ev


def events_window() -> list[dict]:
    ev = [{"type": "session_started", "data": {}}]
    for i in range(RNG.randint(10, 18)):
        ev.append({"type": "window_switch", "data": {"index": i}})
    ev.append({"type": "ai_assistance_signal", "data": {"probability": RNG.uniform(0.6, 0.9)}})
    return ev


BUILDERS = {
    "live_human": events_live,
    "screen_replay": events_replay,
    "voice_clone": events_voice,
    "empty_bot": events_bot,
    "window_switch": events_window,
    "fraud_burst": events_fraud,
}

LABELS = {
    "live_human": {"deepfake": 0, "bot": 0, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0},
    "screen_replay": {"deepfake": 1, "bot": 0, "fraud": 0, "anomaly": 0, "liveness_fail": 1, "voice_clone": 0},
    "voice_clone": {"deepfake": 1, "bot": 0, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 1},
    "empty_bot": {"deepfake": 0, "bot": 1, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0},
    "window_switch": {"deepfake": 0, "bot": 0, "fraud": 0, "anomaly": 1, "liveness_fail": 0, "voice_clone": 0},
    "fraud_burst": {"deepfake": 0, "bot": 0, "fraud": 1, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0},
}


def main() -> None:
    FIX.mkdir(parents=True, exist_ok=True)
    for cls, n in CLASSES.items():
        d = FIX / cls
        d.mkdir(exist_ok=True)
        for i in range(n):
            sess = {
                "id": f"fix_{cls}_{i:03d}",
                "class": cls,
                "labels": LABELS[cls],
                "session": {"type": "interview" if cls != "empty_bot" else "user_verification", "modules": ["interview", "deepfake", "bot", "fraud", "anomaly"]},
                "events": BUILDERS[cls](),
            }
            (d / f"{i:03d}.json").write_text(json.dumps(sess, indent=2), encoding="utf-8")
    manifest = {"classes": CLASSES, "total": sum(CLASSES.values()), "holdout_fraction": 0.2}
    (FIX / "manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")
    print(f"Wrote {manifest['total']} fixtures under {FIX}")


if __name__ == "__main__":
    main()
