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
    "straight_line": 50,
    "teleport_bot": 50,
    "paste_bot": 50,
    "honeypot_bot": 50,
    "replay_bot": 50,
    "webdriver_busy": 50,
    "late_wiggle": 50,
    "scripted_login": 50,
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
    dx = [round(RNG.uniform(-6, 6), 2) for _ in range(16)]
    delays = [round(RNG.uniform(70, 320), 1) for _ in range(8)]
    ev.append({"type": "mouse_activity", "data": {"velocity_variance": RNG.uniform(0.18, 0.4), "robotic": False, "straight_line_ratio": RNG.uniform(0.15, 0.55), "curvature": RNG.uniform(0.4, 1.2), "mouse_dx": dx}})
    ev.append({"type": "typing_pattern", "data": {"cadence_variance": RNG.uniform(0.12, 0.3), "automated": False, "key_delays": delays, "corrections": RNG.randint(1, 4)}})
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


def events_straight() -> list[dict]:
    dx = [1.0] * 16
    return [
        {"type": "session_started", "data": {}},
        {
            "type": "mouse_activity",
            "data": {
                "robotic": True,
                "velocity_variance": 0.01,
                "straight_line_ratio": 0.98,
                "curvature": 0.02,
                "teleport_gaps": 0,
                "mouse_dx": dx,
            },
        },
    ]


def events_teleport() -> list[dict]:
    return [
        {"type": "session_started", "data": {}},
        {
            "type": "mouse_activity",
            "data": {"velocity_variance": 0.4, "robotic": False, "straight_line_ratio": 0.2, "curvature": 0.8, "teleport_gaps": 3},
        },
    ]


def events_paste() -> list[dict]:
    return [
        {"type": "session_started", "data": {}},
        {
            "type": "typing_pattern",
            "data": {
                "automated": True,
                "cadence_variance": 0.01,
                "paste_burst": True,
                "no_corrections": True,
                "corrections": 0,
                "key_delays": [50, 50, 50, 50, 50, 50, 50, 50],
            },
        },
    ]


def events_honeypot() -> list[dict]:
    return [
        {"type": "session_started", "data": {}},
        {"type": "mouse_activity", "data": {"velocity_variance": 0.3, "robotic": False, "straight_line_ratio": 0.4}},
        {"type": "suspicious_activity", "data": {"honeypot": True}},
    ]


def events_replay_path() -> list[dict]:
    return [
        {"type": "session_started", "data": {}},
        {"type": "mouse_activity", "data": {"velocity_variance": 0.22, "robotic": False, "replay_similarity": 0.95, "mouse_dx": [2, -1, 3, 1, 2, -2, 1, 4]}},
    ]


def events_webdriver() -> list[dict]:
    dx = [round(RNG.uniform(-5, 5), 2) for _ in range(12)]
    ev = [{"type": "session_started", "data": {}}]
    for _ in range(8):
        ev.append({"type": "mouse_activity", "data": {"velocity_variance": 0.32, "robotic": False, "straight_line_ratio": 0.35, "curvature": 0.6}})
    ev.append({"type": "mouse_activity", "data": {"velocity_variance": 0.28, "robotic": False, "mouse_dx": dx, "straight_line_ratio": 0.3}})
    ev.append(
        {
            "type": "suspicious_activity",
            "data": {
                "automation_framework": True,
                "webdriver": True,
                "headless_ua": True,
                "automation_global": True,
                "languages_empty": True,
                "webgl_swiftshader": True,
            },
        }
    )
    return ev


def events_late() -> list[dict]:
    dx = [0, 0, 0, 0, 0, 0, 0, 0, 4, 5, 4, 5, 4, 4, 5, 4]
    return [
        {"type": "session_started", "data": {}},
        {"type": "mouse_activity", "data": {"velocity_variance": 0.08, "robotic": True, "mouse_dx": dx, "straight_line_ratio": 0.4, "curvature": 0.5}},
    ]


def events_scripted_login() -> list[dict]:
    ev = [{"type": "session_started", "data": {}}]
    ev.append({"type": "device_change", "data": {"is_new": True}})
    for _ in range(5):
        ev.append({"type": "login_attempt", "data": {"failed": True}})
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
    "straight_line": events_straight,
    "teleport_bot": events_teleport,
    "paste_bot": events_paste,
    "honeypot_bot": events_honeypot,
    "replay_bot": events_replay_path,
    "webdriver_busy": events_webdriver,
    "late_wiggle": events_late,
    "scripted_login": events_scripted_login,
}

_BOT = {"deepfake": 0, "bot": 1, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0}

LABELS = {
    "live_human": {"deepfake": 0, "bot": 0, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0},
    "screen_replay": {"deepfake": 1, "bot": 0, "fraud": 0, "anomaly": 0, "liveness_fail": 1, "voice_clone": 0},
    "voice_clone": {"deepfake": 1, "bot": 0, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 1},
    "empty_bot": {"deepfake": 0, "bot": 1, "fraud": 0, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0},
    "window_switch": {"deepfake": 0, "bot": 0, "fraud": 0, "anomaly": 1, "liveness_fail": 0, "voice_clone": 0},
    "fraud_burst": {"deepfake": 0, "bot": 0, "fraud": 1, "anomaly": 0, "liveness_fail": 0, "voice_clone": 0},
    "straight_line": _BOT,
    "teleport_bot": _BOT,
    "paste_bot": _BOT,
    "honeypot_bot": _BOT,
    "replay_bot": _BOT,
    "webdriver_busy": _BOT,
    "late_wiggle": _BOT,
    "scripted_login": _BOT,
}


def session_type_for(cls: str) -> str:
    if cls == "empty_bot":
        return "user_verification"
    if cls == "scripted_login":
        return "authentication"
    return "interview"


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
                "session": {"type": session_type_for(cls), "modules": ["interview", "deepfake", "bot", "fraud", "anomaly"]},
                "events": BUILDERS[cls](),
            }
            (d / f"{i:03d}.json").write_text(json.dumps(sess, indent=2), encoding="utf-8")
    manifest = {"classes": CLASSES, "total": sum(CLASSES.values()), "holdout_fraction": 0.2}
    (FIX / "manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")
    print(f"Wrote {manifest['total']} fixtures under {FIX}")


if __name__ == "__main__":
    main()
