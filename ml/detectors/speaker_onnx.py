"""Optional speaker embedding.

Loads ml/models/speaker_ecapa.onnx when that file is at least 20 MB.
The expected input is a 16 kHz mono waveform, shape [1, samples].
A missing file leaves speaker_match on the spectral embedding.
"""

from __future__ import annotations

from typing import Optional

import numpy as np

from .runtime import load_session, model_path


class SpeakerONNX:
    def __init__(self) -> None:
        self.session = None
        path = model_path("speaker_ecapa.onnx")
        if not path.exists() or path.stat().st_size < 20_000_000:
            return
        self.session = load_session(path)

    @property
    def ready(self) -> bool:
        return self.session is not None

    def embed(self, audio: np.ndarray) -> Optional[list[float]]:
        if not self.ready or audio is None or audio.size < 1600:
            return None
        wav = np.asarray(audio, dtype=np.float32).reshape(-1)
        if wav.size > 16000 * 3:
            wav = wav[: 16000 * 3]
        values = wav[None, :]
        feeds = {}
        for inp in self.session.get_inputs():
            feeds[inp.name] = values
        out = np.asarray(self.session.run(None, feeds)[0], dtype=np.float32).reshape(-1)
        norm = float(np.linalg.norm(out))
        if norm <= 1e-8:
            return None
        return [round(float(v / norm), 6) for v in out]
