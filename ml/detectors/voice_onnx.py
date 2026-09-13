"""Wav2Vec2 XLSR audio deepfake / clone classifier."""

from __future__ import annotations

from typing import Optional

import numpy as np

from .media import resample_mono
from .runtime import load_session, model_path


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
            return 0.0, 0.5, ["voice_model_missing"]
        if audio is None or audio.size < 1600:
            return 0.15, 0.45, ["audio_too_short"]

        wav = resample_mono(audio, sample_rate, 16000)
        # Cap at 4s so laptop inference stays snappy.
        max_len = 16000 * 4
        if wav.size > max_len:
            wav = wav[:max_len]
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
        return fake, max(0.0, min(1.0, 1.0 - fake)), ["wav2vec2_antispoof"]


def _numpy_dtype(onnx_type: str):
    mapping = {
        "tensor(float)": np.float32,
        "tensor(float16)": np.float16,
        "tensor(int32)": np.int32,
        "tensor(int64)": np.int64,
        "tensor(bool)": np.bool_,
    }
    return mapping.get(onnx_type, np.float32)
