from detectors.heads import lip_sync_risk, temporal_risk


def test_frozen_frames_raise_temporal_risk():
    assert temporal_risk([0.1, 0.1], 0.0) >= 0.72


def test_one_frame_is_not_temporal():
    assert temporal_risk([0.2], None) == 0


def test_lip_sync_flags_cloned_voice_on_a_real_face():
    assert lip_sync_risk(0.1, 0.8) >= 0.8
    assert lip_sync_risk(0.1, 0.1) == 0
