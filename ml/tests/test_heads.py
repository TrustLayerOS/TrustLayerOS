from detectors.heads import av_sync_risk, frozen_flow_risk, lip_sync_risk, temporal_risk


def test_frozen_frames_raise_temporal_risk():
    assert temporal_risk([0.1, 0.1], 0.0) >= 0.72


def test_one_frame_is_not_temporal():
    assert temporal_risk([0.2], None) == 0


def test_low_flow_marks_a_frozen_window():
    assert frozen_flow_risk([0.2, 0.005], 2) >= 0.72
    assert frozen_flow_risk([0.2], 1) == 0


def test_still_mouth_with_speech_raises_av_sync():
    assert av_sync_risk(0.01, 0.4) >= 0.9
    assert av_sync_risk(None, 0.4) == 0
    assert av_sync_risk(0.2, 0.2) == 0


def test_lip_sync_flags_cloned_voice_on_a_real_face():
    assert lip_sync_risk(0.1, 0.8) >= 0.8
    assert lip_sync_risk(0.1, 0.1) == 0
