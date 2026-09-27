#!/usr/bin/env python3
"""Download public ASVspoof 2019 LA sample clips into ml/data/voice.

These are the lab's published samples of consented corpus speakers
(VCTK / ASVspoof, Open Data Commons Attribution). They stay out of git.
This does not record TrustLayer customers.
"""

from __future__ import annotations

import re
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT / "data" / "voice"
PAGE = "https://nii-yamagishilab.github.io/samples-xin/main-asvspoof2019.html"
BASE = "https://nii-yamagishilab.github.io/samples-xin/"
NEED = 20

# Columns on the evaluation table: TTS, voice conversion, bona fide.
TTS_FOLDERS = (
    "sample-SS_3_new",
    "sample-SS_5",
    "sample-SS_6",
    "sample-SS_7_new",
)
CLONE_FOLDERS = (
    "sample-SS_VC_1",
    "sample-VC_2",
    "sample-VC_3_new",
    "sample-VC_5",
)
REAL_FOLDERS = ("sample-human",)


def wav_count(folder: Path) -> int:
    if not folder.is_dir():
        return 0
    return len(list(folder.glob("*.wav")))


def page_sources(html: str) -> list[str]:
    return re.findall(r'src="(samples-asvspoof2019/[^"]+\.wav)"', html)


def pick(srcs: list[str], folders: tuple[str, ...], limit: int) -> list[str]:
    chosen: list[str] = []
    seen: set[str] = set()
    for src in srcs:
        folder = src.split("/")[1]
        if folder not in folders or src in seen:
            continue
        seen.add(src)
        chosen.append(src)
        if len(chosen) >= limit:
            break
    return chosen


def download(url: str, dest: Path) -> None:
    req = urllib.request.Request(url, headers={"User-Agent": "TrustLayerOS-voice-eval/1"})
    with urllib.request.urlopen(req, timeout=60) as resp:
        data = resp.read()
    if len(data) < 1000 or not data.startswith(b"RIFF"):
        raise RuntimeError(f"not a wav: {url}")
    dest.write_bytes(data)


def fill(name: str, srcs: list[str], folders: tuple[str, ...]) -> int:
    folder = DATA / name
    folder.mkdir(parents=True, exist_ok=True)
    have = wav_count(folder)
    if have >= NEED:
        print(f"[skip] {name} already has {have}")
        return have
    urls = pick(srcs, folders, NEED)
    if len(urls) < NEED:
        raise SystemExit(f"{name} only found {len(urls)} sample urls")
    for src in urls:
        system = src.split("/")[1].removeprefix("sample-")
        dest = folder / f"{system}__{Path(src).name}"
        if dest.exists() and dest.stat().st_size > 1000:
            continue
        download(BASE + src, dest)
        print(f"[get] {name} {dest.name}")
    return wav_count(folder)


def main() -> int:
    html = urllib.request.urlopen(PAGE, timeout=60).read().decode("utf-8", "replace")
    srcs = page_sources(html)
    fill("real", srcs, REAL_FOLDERS)
    fill("clone", srcs, CLONE_FOLDERS)
    fill("tts", srcs, TTS_FOLDERS)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
