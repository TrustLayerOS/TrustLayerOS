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

# Each entry: dest filename, list of URLs to try, optional expected min size.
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
    MODELS_DIR.mkdir(parents=True, exist_ok=True)
    print(f"Downloading models into {MODELS_DIR}")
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
    for name, hint in (
        ("speaker_ecapa.onnx", "speaker_match stays spectral-speaker-v0"),
        ("face_embed.onnx", "face_match stays crop-grid-0.1"),
    ):
        dest = MODELS_DIR / name
        if dest.exists() and dest.stat().st_size > 0:
            print(f"[optional] {name} present")
        else:
            print(f"[optional] {name} absent; {hint}")
    print()
    if failed:
        print("Missing (demo will fall back to forensics for these):")
        for name in failed:
            print(f"  - {name}")
        # Face + MiniFAS + ViT are enough for a visual demo. Voice is optional.
        required = {"face_yunet.onnx", "minifasnet_v2.onnx", "deepfake_vit.onnx"}
        if required & set(failed):
            print("Required vision models failed. Re-run this script.")
            return 1
        return 0

    print("All models ready.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
