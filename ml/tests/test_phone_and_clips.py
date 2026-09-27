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


def test_long_call_is_more_than_one_window():
    from detectors.voice_onnx import WINDOW_SAMPLES, audio_windows

    wav = np.zeros(WINDOW_SAMPLES * 2 + 16000, dtype=np.float32)
    chunks = audio_windows(wav)
    assert len(chunks) == 3
    assert chunks[0].size == WINDOW_SAMPLES
    assert chunks[-1].size == 16000


def test_later_quiet_window_does_not_replace_clone(monkeypatch):
    from detectors.voice_onnx import VoiceONNX

    scores = iter([(0.88, 0.2), (0.05, 0.9)])

    def fake_infer(self, wav):
        return next(scores)

    monkeypatch.setattr(VoiceONNX, "_infer_window", fake_infer)
    voice = VoiceONNX.__new__(VoiceONNX)
    voice.session = object()
    clone, live, reasons = voice.score(np.zeros(16000 * 8, dtype=np.float32), 16000)
    assert clone == 0.88
    assert live == 0.2
    assert "voice_window_max" in reasons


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


def test_voice_miss_rate_is_published_without_moving_the_cutoff():
    scored = [("clone", 0.1), ("tts", 0.2), ("real", 0.9)]
    rate, by_class = fit_real_voice.miss_rate(scored, 0.35)
    assert rate == 1.0
    assert by_class["clone"] == 1.0
    assert by_class["tts"] == 1.0
    status = fit_real_voice.build_status(
        {"real": 20, "clone": 20, "tts": 20},
        scored,
        0.35,
        "heuristic-spectral",
    )
    assert status["label_source"] == "real_voice"
    assert status["voice_clone_high"] == 0.35
    assert status["threshold_changed"] is False
    assert status["miss_rate"] == 1.0
