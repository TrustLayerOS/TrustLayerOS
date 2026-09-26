import numpy as np

from detectors.media import resample_mono
from detectors.pipeline import MediaPipeline
from eval import fit_real_thresholds


def test_8k_expands_toward_16k():
    audio = np.sin(2 * np.pi * 440 * np.arange(800) / 8000).astype(np.float32)
    out = resample_mono(audio, 8000, 16000)
    assert out.shape[0] == 1600


def test_score_voice_marks_phone_audio():
    pipe = MediaPipeline()
    out = pipe.score_voice(audio_pcm=[0.05] * 800, sample_rate=8000)
    assert "phone_resampled" in out["reasons"]


def test_real_clip_fit_does_not_require_files():
    assert fit_real_thresholds.ready({"live_webcam": 10, "screen_replay": 0, "face_swap": 0, "virtual_camera": 0}) is False
    assert fit_real_thresholds.ready({name: 50 for name in fit_real_thresholds.CLASSES}) is True
