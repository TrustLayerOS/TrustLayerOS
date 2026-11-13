"""
Download the ONNX models used by the laptop media demo.

Run from TrustLayerOS/ml:
    python download_models.py
"""

from __future__ import annotations

import sys
import urllib.request
from pathlib import Path

MODELS_DIR = Path(__file__).resolve().parent / "models"

# Each entry: dest filename, list of URLs to try, expected min size.
# Voice is required on every external path (demo, deploy). A missing
# voice_wav2vec2.onnx must fail this script, not fall back quietly.
DOWNLOADS: list[tuple[str, list[str], int]] = [
    (
        "face_yunet.onnx",
        [
            "https://github.com/opencv/opencv_zoo/raw/main/models/face_detection_yunet/face_detection_yunet_2023mar.onnx",
            "https://media.githubusercontent.com/media/opencv/opencv_zoo/main/models/face_detection_yunet/face_detection_yunet_2023mar.onnx",
        ],
        50_000,
    ),
    (
        "minifasnet_v2.onnx",
        [
            "https://github.com/yakhyo/face-anti-spoofing/releases/download/weights/MiniFASNetV2.onnx",
        ],
        200_000,
    ),
    (
        "minifasnet_v1se.onnx",
        [
            "https://github.com/yakhyo/face-anti-spoofing/releases/download/weights/MiniFASNetV1SE.onnx",
        ],
        200_000,
    ),
    (
        "deepfake_vit.onnx",
        [
            "https://huggingface.co/onnx-community/Deep-Fake-Detector-v2-Model-ONNX/resolve/main/onnx/model.onnx?download=true",
        ],
        300_000_000,
    ),
    (
        "voice_wav2vec2.onnx",
        [
            "https://huggingface.co/pranjal-pravesh/wav2vec2-large-xlsr-deepfake-audio-classification/resolve/main/model_int8.onnx?download=true",
            "https://huggingface.co/pranjal-pravesh/wav2vec2-large-xlsr-deepfake-audio-classification/resolve/main/model_quantized_matmul_only.onnx?download=true",
        ],
        300_000_000,
    ),
]

# Files a laptop demo or deploy is allowed to claim. Min sizes match the
# loaders. speaker_ecapa.onnx and face_embed.onnx stay optional.
REQUIRED_MODELS: dict[str, int] = {
    "face_yunet.onnx": 50_000,
    "minifasnet_v2.onnx": 200_000,
    "deepfake_vit.onnx": 300_000_000,
    "voice_wav2vec2.onnx": 300_000_000,
}


def required_missing(models_dir: Path, required: dict[str, int] | None = None) -> list[str]:
    """Required files that are absent or smaller than the loader will accept."""
    missing: list[str] = []
    for name, min_size in (REQUIRED_MODELS if required is None else required).items():
        dest = models_dir / name
        if not dest.is_file() or dest.stat().st_size < min_size:
            missing.append(name)
    return missing


class _Progress:
    def __init__(self, name: str) -> None:
        self.name = name
        self.last_pct = -1

    def __call__(self, block_num: int, block_size: int, total: int) -> None:
        if total <= 0:
            return
        pct = int(block_num * block_size * 100 / total)
        if pct >= self.last_pct + 5 or pct >= 100:
            self.last_pct = pct
            mb = total / (1024 * 1024)
            print(f"    {self.name}: {min(pct, 100)}% of {mb:.1f} MB", flush=True)


def _download(url: str, dest: Path) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    # curl resumes dropped Hugging Face connections; urllib often truncates.
    import shutil
    import subprocess

    curl = shutil.which("curl") or shutil.which("curl.exe")
    if curl:
        cmd = [curl, "-L", "--retry", "8", "--retry-all-errors", "-C", "-", "-o", str(dest), url]
        print(f"    using {curl}")
        subprocess.check_call(cmd)
        return

    tmp = dest.with_suffix(dest.suffix + ".part")
    req = urllib.request.Request(
        url,
        headers={"User-Agent": "TrustLayerOS-ml-downloader/0.2"},
    )
    with urllib.request.urlopen(req, timeout=300) as resp, tmp.open("wb") as out:
        total = int(resp.headers.get("Content-Length") or 0)
        progress = _Progress(dest.name)
        copied = 0
        while True:
            chunk = resp.read(1024 * 256)
            if not chunk:
                break
            out.write(chunk)
            copied += len(chunk)
            if total:
                progress(copied, 1, total)
        if total and copied < total * 0.98:
            tmp.unlink(missing_ok=True)
            raise IOError(f"truncated download {copied} < {total}")
    tmp.replace(dest)


def main() -> int:
    with_identity = "--with-identity" in sys.argv
    MODELS_DIR.mkdir(parents=True, exist_ok=True)
    print(f"Downloading models into {MODELS_DIR}")
    if with_identity:
        print(
            "--with-identity: face_embed.onnx / speaker_ecapa.onnx are not auto-fetched "
            "(no stable public URL). Place them under ml/models/ yourself "
            "(face_embed ≥1 MB NCHW 112; speaker_ecapa ≥20 MB 16 kHz)."
        )
    failed: list[str] = []

    for name, urls, min_size in DOWNLOADS:
        dest = MODELS_DIR / name
        if dest.exists() and dest.stat().st_size >= min_size:
            print(f"[skip] {name} already present ({dest.stat().st_size / 1e6:.1f} MB)")
            continue
        ok = False
        for url in urls:
            print(f"[get]  {name}\n      {url}")
            try:
                _download(url, dest)
                size = dest.stat().st_size if dest.exists() else 0
                if size >= min_size:
                    print(f"[ok]   {name} ({size / 1e6:.1f} MB)")
                    ok = True
                    break
                print(f"[warn] {name} too small ({size / 1e6:.1f} MB), trying next")
            except Exception as exc:
                print(f"[warn] {name} failed from this URL: {exc}")
        if not ok:
            failed.append(name)
            if dest.exists() and dest.stat().st_size < min_size:
                dest.unlink()

    print()
    identity_ok = True
    for name, hint, min_size in (
        ("speaker_ecapa.onnx", "speaker_match stays spectral-speaker-v0", 20_000_000),
        ("face_embed.onnx", "face_match stays crop-grid-0.1", 1_000_000),
    ):
        dest = MODELS_DIR / name
        if dest.exists() and dest.stat().st_size >= min_size:
            print(f"[optional] {name} present ({dest.stat().st_size / 1e6:.1f} MB)")
        else:
            identity_ok = False
            print(f"[optional] {name} absent; {hint}")
    print()
    for name in failed:
        if name in REQUIRED_MODELS:
            print(f"[missing] {name}")
        else:
            print(f"[warn] {name} failed; not required for an external path")

    missing = required_missing(MODELS_DIR)
    if missing:
        print("Required models are missing:")
        for name in missing:
            print(f"  - {name}")
        if "voice_wav2vec2.onnx" in missing:
            print("voice_wav2vec2.onnx is required. Spectral rules are not a voice model.")
        print("Re-run this script.")
        return 1

    print("All required models ready.")
    if with_identity and not identity_ok:
        print("Identity models still absent — face/speaker match will use research fallbacks.")
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
