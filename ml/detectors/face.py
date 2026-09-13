"""Face detection via YuNet, with Haar cascade fallback."""

from __future__ import annotations

from typing import Optional

import numpy as np

from .runtime import model_path


class FaceDetector:
    def __init__(self) -> None:
        self.backend = "none"
        self._yn = None
        self._haar = None
        yunet = model_path("face_yunet.onnx")
        try:
            import cv2

            if yunet.exists():
                self._yn = cv2.FaceDetectorYN.create(str(yunet), "", (320, 320), 0.6, 0.3, 5000)
                self.backend = "yunet"
                return
        except Exception:
            self._yn = None
        try:
            import cv2

            cascade = cv2.data.haarcascades + "haarcascade_frontalface_default.xml"
            self._haar = cv2.CascadeClassifier(cascade)
            if not self._haar.empty():
                self.backend = "haar"
        except Exception:
            self._haar = None

    @property
    def ready(self) -> bool:
        return self.backend != "none"

    def detect(self, bgr: np.ndarray) -> Optional[tuple[int, int, int, int]]:
        """Largest face as (x, y, w, h) or None."""
        if bgr is None or bgr.size == 0:
            return None
        h, w = bgr.shape[:2]
        boxes: list[tuple[int, int, int, int]] = []
        if self._yn is not None:
            try:
                self._yn.setInputSize((w, h))
                _, faces = self._yn.detect(bgr)
                if faces is not None:
                    for f in faces:
                        boxes.append((int(f[0]), int(f[1]), int(f[2]), int(f[3])))
            except Exception:
                pass
        if not boxes and self._haar is not None:
            import cv2

            gray = cv2.cvtColor(bgr, cv2.COLOR_BGR2GRAY)
            found = self._haar.detectMultiScale(gray, 1.1, 4, minSize=(48, 48))
            boxes = [(int(x), int(y), int(bw), int(bh)) for (x, y, bw, bh) in found]
        if not boxes:
            return None
        return max(boxes, key=lambda b: b[2] * b[3])

    def crop(self, bgr: np.ndarray, box: tuple[int, int, int, int], scale: float = 1.5) -> np.ndarray:
        import cv2

        h, w = bgr.shape[:2]
        x, y, bw, bh = box
        cx = x + bw / 2.0
        cy = y + bh / 2.0
        side = max(bw, bh) * scale
        x1 = int(round(cx - side / 2.0))
        y1 = int(round(cy - side / 2.0))
        x2 = int(round(cx + side / 2.0))
        y2 = int(round(cy + side / 2.0))
        pad_l = max(0, -x1)
        pad_t = max(0, -y1)
        pad_r = max(0, x2 - w)
        pad_b = max(0, y2 - h)
        x1c, y1c = max(0, x1), max(0, y1)
        x2c, y2c = min(w, x2), min(h, y2)
        crop = bgr[y1c:y2c, x1c:x2c]
        if pad_l or pad_t or pad_r or pad_b:
            crop = cv2.copyMakeBorder(crop, pad_t, pad_b, pad_l, pad_r, cv2.BORDER_CONSTANT)
        return crop

    def crop_antispoof(
        self,
        bgr: np.ndarray,
        box: tuple[int, int, int, int],
        scale: float,
        out_size: tuple[int, int] = (80, 80),
    ) -> np.ndarray:
        """Yakhyo / Silent-Face crop: scale-limited, keep box aspect, resize."""
        import cv2

        src_h, src_w = bgr.shape[:2]
        x, y, box_w, box_h = box
        box_w = max(1, int(box_w))
        box_h = max(1, int(box_h))
        scale = min((src_h - 1) / box_h, (src_w - 1) / box_w, scale)
        new_w = box_w * scale
        new_h = box_h * scale
        cx = x + box_w / 2.0
        cy = y + box_h / 2.0
        x1 = max(0, int(cx - new_w / 2.0))
        y1 = max(0, int(cy - new_h / 2.0))
        x2 = min(src_w - 1, int(cx + new_w / 2.0))
        y2 = min(src_h - 1, int(cy + new_h / 2.0))
        cropped = bgr[y1 : y2 + 1, x1 : x2 + 1]
        if cropped.size == 0:
            cropped = bgr
        return cv2.resize(cropped, out_size, interpolation=cv2.INTER_LINEAR)
