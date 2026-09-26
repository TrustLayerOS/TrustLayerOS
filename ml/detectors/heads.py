"""Temporal and lip-sync summaries. These are not trained networks."""

from __future__ import annotations


def temporal_risk(scores: list[float], temporal_delta: float | None) -> float:
    risk = 0.0
    for prev, cur in zip(scores, scores[1:]):
        risk = max(risk, abs(cur - prev))
    if temporal_delta is not None and temporal_delta < 0.02:
        risk = max(risk, 0.72)
    return risk


def lip_sync_risk(face: float, voice: float) -> float:
    if voice >= 0.35 and face < 0.35:
        return voice
    if face >= 0.5 and voice >= 0.5:
        return (face + voice) / 2
    return 0.0
