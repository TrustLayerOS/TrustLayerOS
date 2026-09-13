"""Decode browser JPEG / WAV / PCM payloads."""

from __future__ import annotations

import base64
import io
import wave
from typing import Optional

import numpy as np


def decode_image_b64(image_b64: str) -> Optional[np.ndarray]:
    """Return RGB uint8 HxWx3, or None."""
    if not image_b64:
        return None
    raw = image_b64
    if "," in raw and raw.strip().startswith("data:"):
        raw = raw.split(",", 1)[1]
    try:
        data = base64.b64decode(raw)
    except Exception:
        return None
    try:
        from PIL import Image

        img = Image.open(io.BytesIO(data)).convert("RGB")
        return np.asarray(img, dtype=np.uint8)
    except Exception:
        return None


def decode_audio(
    audio_b64: str = "",
    audio_pcm: Optional[list[float]] = None,
    sample_rate: int = 16000,
) -> tuple[Optional[np.ndarray], int]:
    """Return (float32 mono waveform, sample_rate)."""
    if audio_pcm:
        return np.asarray(audio_pcm, dtype=np.float32), int(sample_rate or 16000)
    if not audio_b64:
        return None, sample_rate
    raw = audio_b64
    if "," in raw and raw.strip().startswith("data:"):
        raw = raw.split(",", 1)[1]
    try:
        data = base64.b64decode(raw)
    except Exception:
        return None, sample_rate
    try:
        with wave.open(io.BytesIO(data), "rb") as wf:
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
        return audio, sr
    except Exception:
        return None, sample_rate


def resample_mono(audio: np.ndarray, sr: int, target_sr: int = 16000) -> np.ndarray:
    if sr == target_sr or audio.size == 0:
        return audio.astype(np.float32)
    n = max(1, int(round(len(audio) * target_sr / sr)))
    x = np.linspace(0.0, 1.0, num=len(audio), endpoint=False)
    xi = np.linspace(0.0, 1.0, num=n, endpoint=False)
    return np.interp(xi, x, audio.astype(np.float32)).astype(np.float32)


def rgb_to_bgr(rgb: np.ndarray) -> np.ndarray:
    return rgb[:, :, ::-1].copy()
