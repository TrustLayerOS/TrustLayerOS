"""Contract tests that do not load the large ONNX weights."""

from detectors.deepfake_onnx import _calibrate
from detectors.liveness import score_liveness


def test_calibrate_bounds():
    assert 0.0 < _calibrate(0.73, 2.0, 0.42) < 1.0
    assert _calibrate(0.05, 2.0, 0.42) < 0.4


def test_liveness_attested_without_motion():
    score, passed, replay, reasons = score_liveness("blink", {}, [], True)
    assert passed is True
    assert replay < 0.2
    assert "client_attested" in reasons


def test_liveness_unknown_challenge():
    _, _, _, reasons = score_liveness("spin_around", {}, [], False)
    assert "unknown_challenge" in reasons
