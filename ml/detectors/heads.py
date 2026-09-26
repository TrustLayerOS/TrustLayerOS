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


def frozen_flow_risk(flow_values: list[float], frame_count: int) -> float:
    """Low frame-difference energy across a window. A frozen photo stays near 0."""
    if frame_count < 2 or not flow_values:
        return 0.0
    if min(flow_values) < 0.02:
        return 0.72
    return 0.0


def av_sync_risk(mouth_energy: float | None, audio_energy: float | None) -> float:
    """Mouth-band motion versus audio energy. Not a landmark lip-sync network."""
    if mouth_energy is None or audio_energy is None:
        return 0.0
    if audio_energy >= 0.15 and mouth_energy < 0.04:
        return min(1.0, 0.55 + audio_energy)
    if audio_energy < 0.05 and mouth_energy >= 0.2:
        return min(1.0, 0.45 + mouth_energy)
    return 0.0
