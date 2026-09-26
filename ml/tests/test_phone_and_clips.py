import numpy as np

from detectors.face_embed import FaceEmbedONNX
from detectors.media import resample_mono
from detectors.pipeline import MediaPipeline
from detectors.speaker_onnx import SpeakerONNX
from eval import fit_human_map, fit_real_thresholds, fit_real_voice
from eval import train_tabular


def test_8k_expands_toward_16k():
    audio = np.sin(2 * np.pi * 440 * np.arange(800) / 8000).astype(np.float32)
    out = resample_mono(audio, 8000, 16000)
    assert out.shape[0] == 1600


def test_score_voice_marks_phone_audio():
    pipe = MediaPipeline()
    out = pipe.score_voice(audio_pcm=[0.05] * 800, sample_rate=8000)
    assert "phone_resampled" in out["reasons"]


def test_real_label_gates_stay_closed_without_files():
    assert fit_human_map.real_ready({"live": 0, "not": 0}) is False
    assert fit_human_map.real_ready({"live": 50, "not": 50}) is True
    assert train_tabular.behavior_ready({"live_human": 0, "bot": 0, "fraud": 0, "anomaly": 0}) is False
    assert fit_real_voice.ready({"real": 0, "clone": 0, "tts": 0}) is False
    assert SpeakerONNX().ready is False
    assert FaceEmbedONNX().ready is False


def test_real_clip_fit_does_not_require_files():
    assert fit_real_thresholds.ready({"live_webcam": 10, "screen_replay": 0, "face_swap": 0, "virtual_camera": 0}) is False
    assert fit_real_thresholds.ready({name: 50 for name in fit_real_thresholds.CLASSES}) is True
