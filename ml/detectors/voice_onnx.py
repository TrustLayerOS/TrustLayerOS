"""Wav2Vec2 XLSR audio deepfake / clone classifier."""

from __future__ import annotations

from typing import Optional

import numpy as np

from .media import resample_mono
from .runtime import load_session, model_path


# classifyDeepfake treats probabilities under 0.2 as likely_real, and live
# spectral speech starts near 0.08. A missing Wav2Vec2 file stays at this floor.
MISSING_CLONE_FLOOR = 0.55


class VoiceONNX:
    def __init__(self) -> None:
        self.session = None
        path = model_path("voice_wav2vec2.onnx")
        if not path.exists() or path.stat().st_size < 300_000_000:
            return
        self.session = load_session(path)

    @property
    def ready(self) -> bool:
        return self.session is not None

    def score(self, audio: Optional[np.ndarray], sample_rate: int) -> tuple[float, float, list[str]]:
        """
        Returns (clone_probability, liveness_probability, reasons).
        Labels: 0 real, 1 fake.
        """
        if not self.ready:
            # 0.0 would read as a live voice. The file is missing.
            return MISSING_CLONE_FLOOR, 0.35, ["voice_model_missing"]
        if audio is None or audio.size < 1600:
            return 0.15, 0.45, ["audio_too_short"]

        wav = resample_mono(audio, sample_rate, 16000)
        chunks = audio_windows(wav)
        best_fake = 0.0
        best_live = 0.5
        for chunk in chunks:
            fake, live = self._infer_window(chunk)
            # A later quiet window must not replace an earlier clone.
            if fake >= best_fake:
                best_fake, best_live = fake, live
        reasons = ["wav2vec2_antispoof"]
        if len(chunks) > 1:
            reasons.append("voice_window_max")
        return best_fake, best_live, reasons

    def _infer_window(self, wav: np.ndarray) -> tuple[float, float]:
        if wav.size < 16000:
            wav = np.pad(wav, (0, 16000 - wav.size))
        wav = (wav - wav.mean()) / np.sqrt(float(wav.var()) + 1e-7)
        values = wav.astype(np.float32)[None, :]
        feeds = {}
        for inp in self.session.get_inputs():
            if "mask" in inp.name:
                feeds[inp.name] = np.ones(values.shape, dtype=_numpy_dtype(inp.type))
            else:
                feeds[inp.name] = values.astype(_numpy_dtype(inp.type), copy=False)
        logits = np.asarray(self.session.run(None, feeds)[0], dtype=np.float32).reshape(-1)
        e = np.exp(logits - np.max(logits))
        probs = e / e.sum()
        fake = float(probs[1] if probs.size > 1 else probs[0])
        fake = max(0.0, min(1.0, fake))
        return fake, max(0.0, min(1.0, 1.0 - fake))


# 4s at 16 kHz. Short tails below 0.1s are not a window.
WINDOW_SAMPLES = 16000 * 4
MIN_WINDOW = 1600


def audio_windows(wav: np.ndarray, window: int = WINDOW_SAMPLES) -> list[np.ndarray]:
    """Non-overlapping windows covering the whole call, not only the first 4s."""
    if wav.size <= window:
        return [wav]
    chunks: list[np.ndarray] = []
    start = 0
    while start < wav.size:
        chunk = wav[start : start + window]
        if chunk.size < MIN_WINDOW:
            break
        chunks.append(np.array(chunk, copy=True))
        if chunk.size < window:
            break
        start += window
    return chunks or [wav]


def _numpy_dtype(onnx_type: str):
    mapping = {
        "tensor(float)": np.float32,
        "tensor(float16)": np.float16,
        "tensor(int32)": np.int32,
        "tensor(int64)": np.int64,
        "tensor(bool)": np.bool_,
    }
    return mapping.get(onnx_type, np.float32)
