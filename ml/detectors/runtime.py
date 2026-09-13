"""ONNX Runtime session helpers. CUDA / DirectML / CPU, first one that works."""

from __future__ import annotations

import os
from pathlib import Path

MODELS_DIR = Path(os.environ.get("TL_MODELS_DIR", Path(__file__).resolve().parent.parent / "models"))

_PROVIDER_ORDER = (
    "CUDAExecutionProvider",
    "DmlExecutionProvider",
    "CPUExecutionProvider",
)


def models_dir() -> Path:
    MODELS_DIR.mkdir(parents=True, exist_ok=True)
    return MODELS_DIR


def available_providers() -> list[str]:
    try:
        import onnxruntime as ort
    except ImportError:
        return []
    have = set(ort.get_available_providers())
    return [p for p in _PROVIDER_ORDER if p in have]


def load_session(path: Path):
    import onnxruntime as ort

    if not path.exists():
        raise FileNotFoundError(str(path))
    providers = available_providers() or ["CPUExecutionProvider"]
    so = ort.SessionOptions()
    so.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL
    return ort.InferenceSession(str(path), sess_options=so, providers=providers)


def provider_label() -> str:
    prov = available_providers()
    return prov[0] if prov else "unavailable"


def model_path(name: str) -> Path:
    return models_dir() / name
