"""ViT deepfake classifier (onnx-community Deep-Fake-Detector-v2)."""

from __future__ import annotations

import math
from typing import Optional

import numpy as np

from .runtime import load_session, model_path


class DeepfakeONNX:
    def __init__(self) -> None:
        self.session = None
        self.input_name = ""
        path = model_path("deepfake_vit.onnx")
        if not path.exists() or path.stat().st_size < 300_000_000:
            return
        self.session = load_session(path)
        self.input_name = self.session.get_inputs()[0].name

    @property
    def ready(self) -> bool:
        return self.session is not None

    def score(self, rgb: np.ndarray, face_bgr: Optional[np.ndarray] = None) -> tuple[float, list[str]]:
        """
        Returns (deepfake_probability, reasons).
        Prefers a face crop when provided.
        """
        if not self.ready:
            return 0.0, ["deepfake_model_missing"]
        import cv2

        src = face_bgr[:, :, ::-1] if face_bgr is not None else rgb
        logits = 0.5 * (self._logits(src, cv2) + self._logits(src[:, ::-1], cv2))
        if logits.size == 1:
            raw = float(1.0 / (1.0 + np.exp(-logits[0])))
        else:
            e = np.exp(logits - np.max(logits))
            raw = float((e / e.sum())[1])
        # This checkpoint over-flags real webcam JPEG as Deepfake.
        # Temperature + a small real prior keeps true fakes high while
        # pulling typical live-camera scores out of "likely_deepfake".
        prob = _calibrate(raw, temperature=2.0, real_prior=0.42)
        reasons = ["vit_real_face"] if prob < 0.55 else ["vit_deepfake"]
        if face_bgr is None:
            reasons.append("no_face_crop")
        return max(0.0, min(1.0, prob)), reasons

    def _logits(self, rgb: np.ndarray, cv2) -> np.ndarray:
        # preprocessor_config: bilinear, /255, mean/std 0.5
        resized = cv2.resize(rgb, (224, 224), interpolation=cv2.INTER_LINEAR)
        x = resized.astype(np.float32) * (1.0 / 255.0)
        x = (x - 0.5) / 0.5
        x = np.transpose(x, (2, 0, 1))[None, ...]
        inp = self.session.get_inputs()[0]
        if inp.type == "tensor(float16)":
            x = x.astype(np.float16)
        out = self.session.run(None, {self.input_name: x})[0]
        return np.asarray(out, dtype=np.float32).reshape(-1)


def _calibrate(raw: float, temperature: float, real_prior: float) -> float:
    raw = min(1.0 - 1e-6, max(1e-6, float(raw)))
    logit = math.log(raw / (1.0 - raw))
    return float(1.0 / (1.0 + math.exp(-(logit / temperature - real_prior))))
