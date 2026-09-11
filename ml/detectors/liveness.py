"""
Challenge-response liveness + replay checks.

Client sends the prompted action (look_left / look_right / blink) and a
motion summary. We verify the motion agrees with the prompt and that the
frame is not a flat screen replay.
"""

from __future__ import annotations

from typing import Any

from .forensics import score_video


CHALLENGES = {"look_left", "look_right", "blink", "speak_digits"}


def score_liveness(
    challenge: str,
    motion: dict[str, Any] | None,
    video_features: list[float],
    passed_client: bool,
) -> tuple[float, bool, float, list[str]]:
    """
    Returns (liveness_score, passed, replay_risk, reasons).
    """
    reasons: list[str] = []
    motion = motion or {}
    _, replay, forensic_reasons = score_video(video_features)
    reasons.extend(forensic_reasons)

    if challenge and challenge not in CHALLENGES:
        reasons.append("unknown_challenge")

    lr = _f(motion.get("left_right_delta", motion.get("lr_delta")))
    blink = _f(motion.get("blink_delta", motion.get("eye_band_delta")))
    energy = _f(motion.get("temporal_energy", motion.get("motion_energy")))

    match = False
    if passed_client and energy > 0.004 and replay < 0.55:
        match = True
        reasons.append("client_motion_accepted")
    elif challenge == "look_left":
        match = lr < -0.008
        if not match:
            reasons.append("motion_mismatch_look_left")
    elif challenge == "look_right":
        match = lr > 0.008
        if not match:
            reasons.append("motion_mismatch_look_right")
    elif challenge == "blink":
        match = blink > 0.004 or energy > 0.01
        if not match:
            reasons.append("motion_mismatch_blink")
    elif challenge == "speak_digits":
        match = energy > 0.008
        if not match:
            reasons.append("motion_mismatch_speak")
    else:
        match = passed_client and energy > 0.004

    if replay > 0.55:
        reasons.append("likely_replay")
        match = False

    if not passed_client:
        reasons.append("client_reported_fail")
        match = False

    score = 0.15
    if match:
        score = 0.82
        reasons.append("challenge_motion_ok")
    if passed_client and match:
        score = 0.9
    if replay > 0.4:
        score *= 1.0 - 0.5 * replay

    passed = bool(match and replay < 0.55 and score >= 0.5)
    return round(score, 4), passed, round(replay, 4), reasons


def _f(v: Any) -> float:
    try:
        return float(v)
    except (TypeError, ValueError):
        return 0.0
