"""
Challenge-response liveness + replay checks.

Client sends the prompted action (look_left / look_right / blink / speak_digits)
and a motion summary. We verify the motion agrees with the prompt and that the
frame is not a flat screen replay.

passed_client is advisory only — never sufficient for a pass without matching motion.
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
    reasons.extend(r for r in forensic_reasons if r != "no_video_features")
    if "insufficient_evidence" in forensic_reasons:
        reasons.append("insufficient_evidence")

    if challenge and challenge not in CHALLENGES:
        reasons.append("unknown_challenge")

    # A still photo has no path. Only enforce when the client reports a frame count.
    frame_count = motion.get("frame_count")
    if frame_count is not None and challenge in ("look_left", "look_right", "blink"):
        try:
            nframes = int(frame_count)
        except (TypeError, ValueError):
            nframes = 0
        path = _f(motion.get("path_energy", 0.0))
        if nframes < 3:
            reasons.append("single_frame_replay")
            return 0.12, False, round(max(replay, 0.7), 4), reasons
        if path < 0.004:
            reasons.append("static_frames")
            return 0.12, False, round(max(replay, 0.66), 4), reasons

    lr = _f(motion.get("left_right_delta", motion.get("lr_delta")))
    blink = _f(motion.get("blink_delta", motion.get("eye_band_delta")))
    energy = _f(motion.get("temporal_energy", motion.get("motion_energy")))
    peak_left = _f(motion.get("peak_left", 0.0))
    peak_right = _f(motion.get("peak_right", 0.0))
    if peak_left == 0.0 and peak_right == 0.0:
        peak_left = lr
        peak_right = lr
    has_motion = (
        abs(lr) > 1e-6
        or abs(blink) > 1e-6
        or energy > 1e-6
        or abs(peak_left) > 1e-6
        or abs(peak_right) > 1e-6
    )

    if not has_motion:
        reasons.append("missing_motion")
        if passed_client:
            reasons.append("client_attested_ignored")
        return 0.1, False, round(max(replay, 0.55), 4), reasons

    match = False
    if challenge == "look_left":
        match = peak_left < -0.012 or lr < -0.01
        if not match:
            reasons.append("motion_mismatch_look_left")
    elif challenge == "look_right":
        match = peak_right > 0.012 or lr > 0.01
        if not match:
            reasons.append("motion_mismatch_look_right")
    elif challenge == "blink":
        match = abs(blink) > 0.005 or energy > 0.012
        if not match:
            reasons.append("motion_mismatch_blink")
    elif challenge == "speak_digits":
        # Video motion alone is weak for speak_digits; require clear energy.
        # Digit/ASR verification is expected from challenge binding on the API.
        match = energy > 0.01
        expected = motion.get("expected_digits") or motion.get("digits")
        spoken = motion.get("spoken_digits") or motion.get("transcript_digits")
        if expected and spoken:
            match = match and str(expected).strip() == str(spoken).strip()
            if not match:
                reasons.append("digit_mismatch")
        elif expected and not spoken:
            reasons.append("digits_not_verified")
            match = False
        if not match and "digit_mismatch" not in reasons and "digits_not_verified" not in reasons:
            reasons.append("motion_mismatch_speak")
    else:
        # No known challenge → cannot pass (even if client claims success).
        reasons.append("challenge_required")
        match = False

    if passed_client and not match:
        reasons.append("client_attested_ignored")

    if video_features and replay > 0.55:
        reasons.append("likely_replay")
        match = False
    elif not video_features and replay >= 0.5:
        # No features → forensics returns insufficient_evidence with elevated replay.
        match = False

    score = 0.15
    if match:
        reasons.append("challenge_motion_ok")
        score = 0.82 if passed_client else 0.78
    if replay > 0.4:
        score *= 1.0 - 0.5 * replay

    passed = bool(match and replay < 0.55 and score >= 0.5)
    return round(score, 4), passed, round(replay, 4), reasons


def _f(v: Any) -> float:
    try:
        return float(v)
    except (TypeError, ValueError):
        return 0.0
