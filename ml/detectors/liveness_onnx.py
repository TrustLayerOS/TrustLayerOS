"""MiniFASNet silent anti-spoof (print / screen replay).

Weights are the yakhyo ONNX export. That graph wants raw BGR uint8
promoted to float32 (0–255), not (x-127.5)/128. Class 1 is live.
"""

from __future__ import annotations

from typing import Optional

import numpy as np

from .runtime import load_session, model_path


def _softmax(x: np.ndarray) -> np.ndarray:
    e = np.exp(x - np.max(x))
    return e / np.sum(e)


class LivenessONNX:
    def __init__(self) -> None:
        # V2 (scale 2.7) is the reliable webcam model. V1SE is a weak
        # second vote — averaging the two equally rejects live faces.
        self.primary = None
        self.secondary = None
        v2 = model_path("minifasnet_v2.onnx")
        v1 = model_path("minifasnet_v1se.onnx")
        if v2.exists():
            try:
                self.primary = (load_session(v2), 2.7)
            except Exception:
                self.primary = None
        if v1.exists():
            try:
                self.secondary = (load_session(v1), 4.0)
            except Exception:
                self.secondary = None

    @property
    def ready(self) -> bool:
        return self.primary is not None or self.secondary is not None

    def score(self, face_cropper, bgr: np.ndarray, box: Optional[tuple[int, int, int, int]]) -> tuple[float, float, list[str]]:
        """
        Returns (liveness_score, replay_risk, reasons).
        liveness_score is P(real face).
        """
        if not self.ready:
            return 0.5, 0.2, ["liveness_model_missing"]
        if box is None:
            return 0.25, 0.7, ["no_face"]

        live_v2 = self._run(face_cropper, bgr, box, self.primary) if self.primary else None
        live_v1 = self._run(face_cropper, bgr, box, self.secondary) if self.secondary else None

        if live_v2 is not None and live_v1 is not None:
            # V1SE often votes spoof on real webcam frames. Trust V2;
            # only let V1SE nudge when V2 is uncertain.
            if live_v2 >= 0.55:
                live = 0.88 * live_v2 + 0.12 * live_v1
            else:
                live = 0.65 * live_v2 + 0.35 * live_v1
        elif live_v2 is not None:
            live = live_v2
        else:
            live = float(live_v1 or 0.5)

        live = float(max(0.0, min(1.0, live)))
        replay = max(0.0, min(1.0, 1.0 - live))
        reasons = ["minifasnet"]
        if live < 0.40:
            reasons.append("likely_replay")
        return live, replay, reasons

    def _run(self, face_cropper, bgr: np.ndarray, box: tuple[int, int, int, int], model) -> float:
        sess, scale = model
        crop = face_cropper.crop_antispoof(bgr, box, scale=scale, out_size=(80, 80))
        # yakhyo onnx_inference.py: astype(float32), no /255, no mean-std.
        x = crop.astype(np.float32)
        x = np.transpose(x, (2, 0, 1))[None, ...]
        inp = sess.get_inputs()[0].name
        out = np.asarray(sess.run(None, {inp: x})[0], dtype=np.float32).reshape(-1)
        prob = _softmax(out)
        return float(prob[1] if prob.size > 1 else prob[0])
