"""
Development fallback when voice_wav2vec2.onnx is absent.

These spectral cues are not the voice model. download_models.py fails if
that file is missing, and MediaPipeline does not publish a likely-real
clone score from this path.

Voice authenticity: clone vs live using classic spectral cues.

Features expected from the SDK (see extractAudioFeatures):
  0 rms, 1 zcr, 2 spectral_centroid, 3 spectral_flatness,
  4 pitch_hz, 5 pitch_stability, 6 harmonic_ratio, 7 silence_ratio
Synthetic / TTS speech is typically flatter, more pitch-stable, and
has unnatural harmonic ratios.
"""

from __future__ import annotations


def score_voice(features: list[float]) -> tuple[float, float, list[str]]:
    """
    Returns (clone_probability, liveness_probability, reasons).
    """
    if not features:
        # Absence of evidence is not authenticity — fail closed.
        return 0.55, 0.35, ["no_audio_features", "insufficient_evidence"]


    vec = list(features) + [0.0] * 8
    rms, zcr, centroid, flatness, pitch, stability, harmonic, silence = vec[:8]
    reasons: list[str] = []
    clone = 0.08

    if flatness > 0.65:
        clone += 0.28
        reasons.append("high_spectral_flatness")
    if stability > 0.85 and pitch > 0:
        clone += 0.22
        reasons.append("unnatural_pitch_stability")
    if harmonic > 0.92:
        clone += 0.18
        reasons.append("synthetic_harmonic_ratio")
    if 0.0 < zcr < 0.02:
        clone += 0.12
        reasons.append("too_low_zero_crossing")
    if rms < 0.01:
        clone += 0.1
        reasons.append("near_silent_or_gated")
    if silence > 0.7:
        clone += 0.08

    # Live speech: moderate jitter, mid flatness, audible energy.
    liveness = 0.5
    if 0.02 < rms < 0.6:
        liveness += 0.15
    if 0.15 < flatness < 0.55:
        liveness += 0.15
    if 0.2 < stability < 0.8:
        liveness += 0.12
    if clone > 0.5:
        liveness -= 0.35
        reasons.append("voice_clone_risk")

    clone = max(0.0, min(1.0, clone))
    liveness = max(0.0, min(1.0, liveness))
    return round(clone, 4), round(liveness, 4), reasons
