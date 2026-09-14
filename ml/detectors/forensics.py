"""
Frequency-domain and color forensic scoring for sampled video frames.

This is a documented signal-processing detector (spectral energy, chroma
correlation, replay flatness) — not a trained deepfake CNN. Coefficients
are fixed and labeled so evaluate confidence stays honest.
"""

from __future__ import annotations

import math
from typing import Iterable


# Linear weights over the 32-d client feature vector (see SDK extractFrameFeatures).
# Positive weight → more synthetic / replay-like.
_WEIGHTS = [
    0.02, 0.02, 0.02,  # RGB means
    -0.08, -0.08, -0.08,  # low RGB std → flat/replay
    0.12, 0.10, 0.10,  # unnatural channel correlation
    -0.15,  # low edge energy → screen replay
    0.18, 0.14, 0.10, 0.22,  # 4-band frequency (high band = GAN peak / or missing)
    0.0, 0.0,  # width/height unused
    0.08,  # saturation
    0.12,  # highlight clip
    0.05,  # dark ratio
    -0.10,  # local contrast (low = replay)
    0.02, 0.02, 0.02, 0.02,  # quadrants
    0.25,  # temporal delta (too low = frozen replay)
    0.10,  # chroma noise
    0.16,  # blockiness
    -0.04,  # skin fraction
    0.08,  # center vs edge
    0.30,  # replay flatness
]


def score_video(features: list[float]) -> tuple[float, float, list[str]]:
    """
    Returns (deepfake_probability, replay_risk, reasons).
    """
    if not features:
        # Absence of evidence is not authenticity — fail closed.
        return 0.55, 0.55, ["no_video_features", "insufficient_evidence"]


    vec = _pad(features, 32)
    logit = -1.4
    reasons: list[str] = []

    for w, x in zip(_WEIGHTS, vec):
        logit += w * float(x)

    # High-frequency band (index 13) missing while low bands high → upscaled still.
    if vec[10] > 0.6 and vec[13] < 0.08:
        logit += 0.9
        reasons.append("missing_high_frequency")

    # Very low edge energy + high flatness → photo of a screen / replay.
    replay = _clamp01(0.15 + 0.7 * vec[31] + 0.4 * (1.0 - vec[9]))
    if replay > 0.45:
        reasons.append("replay_flatness")
        logit += 0.6

    # Near-zero temporal change on a "live" stream.
    if len(features) > 26 and vec[26] < 0.02:
        reasons.append("frozen_frame")
        logit += 0.5

    if vec[9] < 0.08:
        reasons.append("low_edge_energy")

    if 0.15 < vec[28] < 0.9 and vec[28] > 0.35:
        reasons.append("compression_blockiness")

    prob = _sigmoid(logit)
    return _clamp01(prob), _clamp01(replay), reasons


def _pad(features: Iterable[float], n: int) -> list[float]:
    out = [float(x) for x in features][:n]
    if len(out) < n:
        out.extend([0.0] * (n - len(out)))
    return out


def _sigmoid(x: float) -> float:
    if x >= 20:
        return 1.0
    if x <= -20:
        return 0.0
    return 1.0 / (1.0 + math.exp(-x))


def _clamp01(x: float) -> float:
    return max(0.0, min(1.0, x))
