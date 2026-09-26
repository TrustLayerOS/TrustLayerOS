"""Contract tests that do not load the large ONNX weights."""

from detectors.deepfake_onnx import _calibrate
from detectors.liveness import score_liveness
from detectors.forensics import score_video
from detectors.voice import score_voice


def test_calibrate_bounds():
    assert 0.0 < _calibrate(0.73, 1.35, 0.18) < 1.0
    assert _calibrate(0.05, 1.35, 0.18) < 0.4


def test_liveness_attested_without_motion_fails():
    """Client-attested pass with empty motion must never succeed."""
    score, passed, replay, reasons = score_liveness("blink", {}, [], True)
    assert passed is False
    assert "missing_motion" in reasons
    assert "client_attested_ignored" in reasons
    assert score < 0.5


def test_liveness_motion_match_passes():
    motion = {"blink_delta": 0.02, "temporal_energy": 0.02}
    # Provide some features so forensics does not force insufficient_evidence.
    feats = [0.4] * 32
    feats[9] = 0.4
    feats[31] = 0.1
    score, passed, replay, reasons = score_liveness("blink", motion, feats, False)
    assert passed is True
    assert "challenge_motion_ok" in reasons


def test_liveness_single_frame_fails():
    _, passed, _, reasons = score_liveness(
        "blink",
        {"blink_delta": 0.05, "temporal_energy": 0.05, "frame_count": 1, "path_energy": 0.0},
        [0.4] * 32,
        True,
    )
    assert passed is False
    assert "single_frame_replay" in reasons


def test_face_match_without_images_omits_similarity():
    from detectors.face_match import _empty

    out = _empty(["no_face_frame"])
    assert out["face_found"] is False
    assert out["similarity"] is None


def test_liveness_unknown_challenge():
    _, _, _, reasons = score_liveness("spin_around", {"temporal_energy": 0.05}, [], False)
    assert "unknown_challenge" in reasons or "challenge_required" in reasons


def test_empty_video_features_fail_closed():
    prob, replay, reasons = score_video([])
    assert "insufficient_evidence" in reasons
    assert prob >= 0.5
    assert replay >= 0.5


def test_empty_audio_features_fail_closed():
    clone, live, reasons = score_voice([])
    assert "insufficient_evidence" in reasons
    assert clone >= 0.5
