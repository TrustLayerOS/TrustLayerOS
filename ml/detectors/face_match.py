"""Same-session face similarity on detected crops.

This is a normalized crop comparison computed on the server. It is not a
face-recognition network and it is not proof of personhood.
"""

from __future__ import annotations

from typing import Any, Optional

import numpy as np

from .face_embed import FaceEmbedONNX
from .media import decode_image_b64, rgb_to_bgr
from .pipeline import get_pipeline

_EMBEDDER: Optional[FaceEmbedONNX] = None

MATCH_AT = 0.72


def match_images(reference_b64: str, probe_b64: str) -> dict[str, Any]:
    pipe = get_pipeline()
    return _match(pipe.face, reference_b64, probe_b64)


def _match(face, reference_b64: str, probe_b64: str) -> dict[str, Any]:
    reasons: list[str] = []
    ref = decode_image_b64(reference_b64)
    probe = decode_image_b64(probe_b64)
    if ref is None or probe is None:
        reasons.append("no_face_frame")
        return _empty(reasons)

    if not getattr(face, "ready", False):
        reasons.append("face_detector_missing")
        return _empty(reasons)

    ref_box = face.detect(rgb_to_bgr(ref))
    probe_box = face.detect(rgb_to_bgr(probe))
    if ref_box is None or probe_box is None:
        reasons.append("no_face")
        return _empty(reasons)

    ref_crop = face.crop(rgb_to_bgr(ref), ref_box, scale=1.2)
    probe_crop = face.crop(rgb_to_bgr(probe), probe_box, scale=1.2)
    similarity, implementation = _similarity(ref_crop, probe_crop, reasons)
    matched = similarity >= MATCH_AT
    reasons.append("face_match_computed")
    if not matched:
        reasons.append("face_mismatch")
    return {
        "face_found": True,
        "similarity": round(float(similarity), 4),
        "matched": matched,
        "reasons": reasons,
        "implementation": implementation,
    }


def _empty(reasons: list[str]) -> dict[str, Any]:
    return {
        "face_found": False,
        "similarity": None,
        "matched": None,
        "reasons": reasons,
        "implementation": "crop-grid-0.1",
    }


def _embedder() -> FaceEmbedONNX:
    global _EMBEDDER
    if _EMBEDDER is None:
        try:
            _EMBEDDER = FaceEmbedONNX()
        except Exception:
            missing = FaceEmbedONNX.__new__(FaceEmbedONNX)
            missing.session = None
            _EMBEDDER = missing
    return _EMBEDDER


def _similarity(ref_crop: np.ndarray, probe_crop: np.ndarray, reasons: list[str]) -> tuple[float, str]:
    try:
        net = _embedder()
        if net.ready:
            left = net.embed(ref_crop)
            right = net.embed(probe_crop)
            if left is not None and right is not None:
                return _cosine(left, right), "onnx-face-embed"
            reasons.append("face_embed_fallback")
    except Exception:
        reasons.append("face_embed_fallback")
    return _cosine(_embed(ref_crop), _embed(probe_crop)), "crop-grid-0.1"


def _embed(bgr: np.ndarray) -> np.ndarray:
    import cv2

    gray = cv2.cvtColor(bgr, cv2.COLOR_BGR2GRAY)
    small = cv2.resize(gray, (32, 32), interpolation=cv2.INTER_AREA).astype(np.float32)
    small = (small - small.mean()) / (small.std() + 1e-6)
    return small.reshape(-1)


def _cosine(a: np.ndarray, b: np.ndarray) -> float:
    denom = float(np.linalg.norm(a) * np.linalg.norm(b))
    if denom <= 1e-8:
        return 0.0
    sim = float(np.dot(a, b) / denom)
    return max(0.0, min(1.0, (sim + 1.0) / 2.0))
