"""Optional enrolled-person embedding.

Loads ml/models/face_embed.onnx when that file is at least 1 MB.
The expected input is NCHW RGB 1x3x112x112 in 0..1.
A missing file keeps the crop-grid cosine.
"""

from __future__ import annotations

from typing import Optional

import numpy as np

from .runtime import load_session, model_path


class FaceEmbedONNX:
    def __init__(self) -> None:
        self.session = None
        path = model_path("face_embed.onnx")
        if not path.exists() or path.stat().st_size < 1_000_000:
            return
        self.session = load_session(path)

    @property
    def ready(self) -> bool:
        return self.session is not None

    def embed(self, bgr: np.ndarray) -> Optional[np.ndarray]:
        if not self.ready:
            return None
        import cv2

        rgb = cv2.cvtColor(bgr, cv2.COLOR_BGR2RGB)
        small = cv2.resize(rgb, (112, 112), interpolation=cv2.INTER_AREA).astype(np.float32) / 255.0
        values = np.transpose(small, (2, 0, 1))[None, :]
        feeds = {self.session.get_inputs()[0].name: values}
        out = np.asarray(self.session.run(None, feeds)[0], dtype=np.float32).reshape(-1)
        norm = float(np.linalg.norm(out))
        if norm <= 1e-8:
            return None
        return out / norm
