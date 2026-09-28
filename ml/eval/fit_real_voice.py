#!/usr/bin/env python3
"""Score private voice clips. Does not invent a ROC or move the cutoff.

Looks in ml/data/voice/{real,clone,tts} for wav or json files.
Each class needs at least 20 files. A short set exits 0 and writes nothing.
When the set is full, the miss rate is written as measured. voice_clone_high
stays where it is, including when most clone and TTS clips are missed.
"""

from __future__ import annotations

import json
import wave
from datetime import date
from pathlib import Path

import numpy as np

try:
    from detectors.pipeline import MediaPipeline
except ImportError:  # script: python fit_real_voice.py
    from pathlib import Path as _Path
    import sys

    sys.path.insert(0, str(_Path(__file__).resolve().parents[1]))
    from detectors.pipeline import MediaPipeline

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT / "data" / "voice"
STATUS = Path(__file__).resolve().parents[2] / "internal" / "calibration" / "voice_set.json"
THRESHOLDS = Path(__file__).resolve().parents[2] / "internal" / "calibration" / "thresholds.json"
CLASSES = ("real", "clone", "tts")
POSITIVE = ("clone", "tts")
MIN_PER_CLASS = 20
SOURCE = (
    "ASVspoof 2019 LA public samples (Open Data Commons Attribution). "
    "Speakers are that dataset's consented voices, not TrustLayer customers."
)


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


def read_wav(path: Path) -> tuple[np.ndarray, int]:
    with wave.open(str(path), "rb") as wf:
        sr = wf.getframerate()
        nch = wf.getnchannels()
        sw = wf.getsampwidth()
        frames = wf.readframes(wf.getnframes())
    if sw == 2:
        audio = np.frombuffer(frames, dtype=np.int16).astype(np.float32) / 32768.0
    elif sw == 4:
        audio = np.frombuffer(frames, dtype=np.int32).astype(np.float32) / 2147483648.0
    else:
        audio = np.frombuffer(frames, dtype=np.uint8).astype(np.float32) / 128.0 - 1.0
    if nch > 1:
        audio = audio.reshape(-1, nch).mean(axis=1)
    return np.ascontiguousarray(audio, dtype=np.float32), int(sr)


def audio_features(audio: np.ndarray, sr: int) -> list[float]:
    """Same eight cues the spectral scorer reads, taken from the waveform."""
    x = np.asarray(audio, dtype=np.float32)
    n = int(x.size)
    if n == 0:
        return [0.0] * 8
    rms = float(np.sqrt(np.mean(x * x) + 1e-12))
    signs = np.sign(x)
    signs[signs == 0] = 1
    zcr = float(np.mean(signs[1:] != signs[:-1])) if n > 1 else 0.0
    silence = float(np.mean(np.abs(x) < 0.01))
    window = x[: min(n, sr * 2)]
    spec = np.abs(np.fft.rfft(window)) + 1e-8
    centroid = float(np.sum(np.arange(spec.size) * spec) / np.sum(spec) / spec.size)
    flat = float(np.exp(np.mean(np.log(spec))) / np.mean(spec))
    peak = 0.0
    best_lag = 0
    cap = window[: min(window.size, 4000)]
    energy = float(np.dot(cap, cap)) + 1e-6
    min_lag = max(16, int(sr / 400))
    max_lag = min(int(sr / 70), cap.size // 2)
    for lag in range(min_lag, max(min_lag + 1, max_lag)):
        acc = float(np.dot(cap[:-lag], cap[lag:]))
        if acc > peak:
            peak = acc
            best_lag = lag
    pitch = (sr / best_lag) / 8000.0 if best_lag else 0.0
    stability = min(1.0, peak / energy) if peak > 0 else 0.0
    harmonic = min(1.0, float(np.mean(spec)) / 10.0)
    return [rms, zcr, centroid, flat, pitch, stability, harmonic, silence]


def clip_score(pipe: MediaPipeline, path: Path) -> tuple[float, str]:
    audio, sr = read_wav(path)
    feats = audio_features(audio, sr)
    out = pipe.score_voice(audio_features=feats, audio_pcm=audio.tolist(), sample_rate=sr)
    impl = str(out["implementation"])
    if impl == "onnx-voice":
        return float(out["clone_probability"]), impl
    # Without Wav2Vec2 the product score fails closed, so it cannot measure
    # misses. The published miss rate stays the raw spectral reading.
    from detectors.voice import score_voice

    spectral, _, _ = score_voice(feats)
    return float(spectral), impl


def miss_rate(scored: list[tuple[str, float]], threshold: float) -> tuple[float, dict[str, float]]:
    """Share of clone and TTS clips below the current cutoff. Real clips are not misses."""
    by_class: dict[str, float] = {}
    positives: list[float] = []
    for name in POSITIVE:
        scores = [score for label, score in scored if label == name]
        positives.extend(scores)
        by_class[name] = (sum(score < threshold for score in scores) / len(scores)) if scores else 0.0
    rate = (sum(score < threshold for score in positives) / len(positives)) if positives else 0.0
    return rate, by_class


def current_threshold() -> float:
    doc = json.loads(THRESHOLDS.read_text(encoding="utf-8"))
    return float(doc["voice_clone_high"])


def build_status(
    found: dict[str, int],
    scored: list[tuple[str, float]],
    threshold: float,
    scorer: str,
) -> dict:
    rate, by_class = miss_rate(scored, threshold)
    return {
        "label_source": "real_voice",
        "n_samples": sum(found.values()),
        "counts": found,
        "calibrated_on": date.today().isoformat(),
        "voice_clone_high": threshold,
        "threshold_changed": False,
        "miss_rate": round(rate, 4),
        "miss_rate_by_class": {name: round(value, 4) for name, value in by_class.items()},
        "scorer": scorer,
        "source": SOURCE,
        "note": (
            "Miss rate is the share of clone and TTS clips scored below voice_clone_high. "
            "That cutoff was not lowered to hide the misses. This is not a voice ROC."
        ),
    }


def main() -> int:
    found = counts()
    if not ready(found):
        print(f"voice clips short {found}; leaving the voice eval set unchanged")
        return 0
    before = THRESHOLDS.read_text(encoding="utf-8")
    threshold = current_threshold()
    pipe = MediaPipeline()
    scored: list[tuple[str, float]] = []
    scorer = "heuristic-spectral"
    for name in CLASSES:
        paths = sorted((DATA / name).glob("*.wav"))
        if not paths:
            # JSON-only rows have no waveform to score; do not pretend they were heard.
            print(f"voice clips short {found}; class {name} has no wav files")
            return 0
        for path in paths:
            score, impl = clip_score(pipe, path)
            if impl == "onnx-voice":
                scorer = impl
            scored.append((name, score))
    status = build_status(found, scored, threshold, scorer)
    STATUS.write_text(json.dumps(status, indent=2) + "\n", encoding="utf-8")
    after = THRESHOLDS.read_text(encoding="utf-8")
    if after != before:
        THRESHOLDS.write_text(before, encoding="utf-8")
        raise SystemExit("voice_clone_high was modified; restored and aborted")
    print(
        f"wrote {STATUS} n_samples={status['n_samples']} "
        f"miss_rate={status['miss_rate']} voice_clone_high={threshold}"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
