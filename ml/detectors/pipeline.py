"""Load ONNX detectors once and score a frame / clip."""

from __future__ import annotations

import logging
from typing import Any, Optional

from .deepfake_onnx import DeepfakeONNX
from .heads import lip_sync_risk, temporal_risk
from .face import FaceDetector
from .forensics import score_video
from .liveness import score_liveness
from .liveness_onnx import LivenessONNX
from .media import decode_audio, decode_image_b64, resample_mono, rgb_to_bgr
from .runtime import provider_label
from .face_embed import FaceEmbedONNX
from .speaker_onnx import SpeakerONNX
from .voice import score_voice
from .voice_onnx import MISSING_CLONE_FLOOR, VoiceONNX

logger = logging.getLogger(__name__)


class MediaPipeline:
    def __init__(self) -> None:
        try:
            self.face = FaceDetector()
        except Exception as exc:
            logger.warning("face detector unavailable: %s", exc)
            self.face = FaceDetector.__new__(FaceDetector)
            self.face.backend = "none"
            self.face._yn = None
            self.face._haar = None
        self.deepfake = _safe("deepfake", DeepfakeONNX)
        self.liveness = _safe("liveness", LivenessONNX)
        self.voice = _safe("voice", VoiceONNX)
        self.speaker = _safe("speaker", SpeakerONNX)
        self.face_embed = _safe("face_embed", FaceEmbedONNX)
        self.provider = provider_label()
        logger.info(
            "media pipeline provider=%s face=%s deepfake=%s liveness=%s voice=%s speaker=%s face_embed=%s",
            self.provider,
            self.face.backend,
            self.deepfake.ready,
            self.liveness.ready,
            self.voice.ready,
            getattr(self.speaker, "ready", False),
            getattr(self.face_embed, "ready", False),
        )

    def status(self) -> dict[str, Any]:
        return {
            "provider": self.provider,
            "implementation": self.implementation,
            "models": {
                "face": self.face.ready,
                "face_backend": self.face.backend,
                "deepfake": self.deepfake.ready,
                "liveness": self.liveness.ready,
                "voice": self.voice.ready,
                "speaker": bool(getattr(self.speaker, "ready", False)),
                "face_embed": bool(getattr(self.face_embed, "ready", False)),
            },
        }

    @property
    def implementation(self) -> str:
        if self.deepfake.ready or self.liveness.ready or self.voice.ready:
            return "onnx-0.2.0"
        return "forensics-0.1.0"

    def score_deepfake(
        self,
        image_b64: str = "",
        video_features: Optional[list[float]] = None,
        audio_features: Optional[list[float]] = None,
        audio_b64: str = "",
        audio_pcm: Optional[list[float]] = None,
        sample_rate: int = 16000,
    ) -> dict[str, Any]:
        video_features = video_features or []
        audio_features = audio_features or []
        forensic_prob, forensic_replay, forensic_reasons = score_video(video_features)
        reasons = [r for r in forensic_reasons if r != "no_video_features"]
        rgb = decode_image_b64(image_b64)
        vit_prob = 0.0
        face_found = False
        if rgb is not None:
            bgr = rgb_to_bgr(rgb)
            box = self.face.detect(bgr)
            face_found = box is not None
            crop = self.face.crop(bgr, box, scale=1.3) if box else None
            if not face_found:
                reasons.append("no_face")
            if self.deepfake.ready:
                vit_prob, vit_reasons = self.deepfake.score(rgb, crop)
                reasons.extend(vit_reasons)
            elif crop is None:
                reasons.append("deepfake_model_missing")

        clone = 0.0
        has_audio = bool(audio_features or audio_b64 or audio_pcm)
        if has_audio:
            voice_out = self.score_voice(
                audio_features=audio_features,
                audio_b64=audio_b64,
                audio_pcm=audio_pcm,
                sample_rate=sample_rate,
            )
            clone = float(voice_out["clone_probability"])
            reasons.extend(voice_out.get("reasons") or [])

        if self.deepfake.ready and rgb is not None:
            # Face crop is the signal. Empty forensic / audio must not lift a live frame.
            extra = forensic_replay * 0.25 if video_features else 0.0
            prob = max(vit_prob, extra, clone * 0.7 if has_audio else 0.0)
            if not face_found:
                prob = min(1.0, prob + 0.08)
            confidence = 0.78 if face_found else 0.55
        else:
            prob = min(1.0, max(forensic_prob, forensic_replay * 0.85, clone * 0.9))
            confidence = 0.55 if video_features or audio_features else 0.4

        delta = float(video_features[26]) if len(video_features) > 26 else None
        temporal = temporal_risk([vit_prob] if rgb is not None else [], delta)
        if temporal >= 0.45:
            reasons.append("temporal_risk")
            prob = max(prob, temporal if delta is not None and delta < 0.02 else prob)
        lip = lip_sync_risk(vit_prob if self.deepfake.ready else prob, clone) if has_audio else 0.0
        if lip >= 0.35:
            reasons.append("lip_sync_heuristic")
            prob = max(prob, lip * 0.9)

        if has_audio and not getattr(self.voice, "ready", False):
            # A missing voice file must not leave the combined call looking live.
            prob = max(prob, MISSING_CLONE_FLOOR)
        if prob < 0.55:
            status = "likely_real"
        elif prob < 0.80:
            status = "suspicious"
        else:
            status = "likely_deepfake"

        return {
            "deepfake_probability": round(float(prob), 4),
            "confidence": round(float(confidence), 3),
            "status": status,
            "replay_risk": round(float(forensic_replay), 4),
            "temporal_risk": round(float(temporal), 4),
            "lip_sync_risk": round(float(lip), 4),
            "reasons": _unique(reasons),
            "implementation": self.implementation,
            "face_found": face_found,
            "vit_probability": round(float(vit_prob), 4),
        }

    def score_liveness_req(
        self,
        challenge: str = "",
        motion: Optional[dict] = None,
        video_features: Optional[list[float]] = None,
        passed_client: bool = False,
        image_b64: str = "",
    ) -> dict[str, Any]:
        video_features = video_features or []
        motion = motion or {}
        score, passed, replay, reasons = score_liveness(
            challenge, motion, video_features, passed_client
        )
        rgb = decode_image_b64(image_b64)
        face_found = False
        if rgb is not None and self.face.ready:
            box = self.face.detect(rgb_to_bgr(rgb))
            face_found = box is not None
            if not face_found:
                reasons = list(reasons) + ["no_face"]
                return {
                    "liveness_score": 0.12,
                    "passed": False,
                    "replay_risk": round(float(max(replay, 0.72)), 4),
                    "confidence": 0.7,
                    "reasons": _unique(reasons),
                    "implementation": self.implementation,
                    "face_found": False,
                }
        if rgb is not None and self.liveness.ready:
            bgr = rgb_to_bgr(rgb)
            box = self.face.detect(bgr)
            live, spoof, extra = self.liveness.score(self.face, bgr, box)
            reasons = list(reasons) + extra
            has_motion = bool(motion)
            if has_motion:
                score = 0.35 * score + 0.65 * live
            else:
                score = 0.15 * score + 0.85 * live
            replay = spoof if not video_features else max(replay * 0.35, spoof)
            # Anti-spoof can only fail or reinforce — never override a challenge
            # motion mismatch / missing challenge with a silent FAS pass.
            motion_failed = any(
                r.startswith("motion_mismatch")
                or r in ("missing_motion", "challenge_required", "digit_mismatch", "digits_not_verified")
                for r in reasons
            )
            if live < 0.35:
                passed = False
                reasons.append("minifas_fail")
            elif motion_failed or not challenge:
                if live >= 0.70:
                    reasons.append("live_face_insufficient_without_challenge")
                passed = False
            elif live >= 0.70 and passed:
                reasons.append("live_face")
            elif live >= 0.55 and passed:
                reasons.append("live_face")
            elif live >= 0.70 and not passed:
                # Strong FAS but challenge motion did not match — still fail.
                reasons.append("live_face_motion_required")
                passed = False

        return {
            "liveness_score": round(float(score), 4),
            "passed": bool(passed),
            "replay_risk": round(float(replay), 4),
            "confidence": 0.84 if self.liveness.ready else 0.6,
            "reasons": _unique(reasons),
            "implementation": self.implementation,
            "face_found": face_found,
        }

    def score_voice(
        self,
        audio_features: Optional[list[float]] = None,
        audio_b64: str = "",
        audio_pcm: Optional[list[float]] = None,
        sample_rate: int = 16000,
    ) -> dict[str, Any]:
        audio_features = audio_features or []
        if audio_features:
            clone_f, live_f, reasons_f = score_voice(audio_features)
        else:
            clone_f, live_f, reasons_f = score_voice([])
        audio, sr = decode_audio(audio_b64, audio_pcm, sample_rate)
        phone_reasons: list[str] = []
        orig_sr = int(sr or sample_rate or 16000)
        if audio is not None and orig_sr != 16000:
            audio = resample_mono(audio, orig_sr, 16000)
            sr = 16000
            if orig_sr == 8000:
                phone_reasons.append("phone_resampled")
        clone_m, live_m, reasons_m = (0.0, 0.5, [])
        if self.voice.ready and audio is not None:
            try:
                clone_m, live_m, reasons_m = self.voice.score(audio, sr)
                clone = max(clone_m, clone_f * 0.6)
                live = live_m
                conf = 0.84
            except Exception as exc:
                logger.warning("voice onnx failed, using forensics: %s", exc)
                clone, live = clone_f, live_f
                reasons_m = ["voice_onnx_fallback"]
                conf = 0.55 if audio_features else 0.4
        else:
            clone, live = clone_f, live_f
            conf = 0.55 if audio_features else 0.4
            reasons_m = list(reasons_m) + ["voice_model_missing"]
            if not getattr(self.voice, "ready", False):
                # Spectral cues can stay in the reasons. The published score
                # cannot look like a live voice when Wav2Vec2 did not load.
                clone = max(float(clone), MISSING_CLONE_FLOOR)
                live = min(float(live), round(1.0 - MISSING_CLONE_FLOOR, 4))
        reasons = _unique(list(reasons_f) + list(reasons_m) + phone_reasons)
        model_ran = self.voice.ready and audio is not None and "voice_onnx_fallback" not in reasons and "voice_model_missing" not in reasons
        speaker_embedding = None
        speaker_impl = ""
        speaker = getattr(self, "speaker", None)
        if speaker is not None and getattr(speaker, "ready", False) and audio is not None:
            try:
                speaker_embedding = speaker.embed(audio)
                if speaker_embedding:
                    speaker_impl = "onnx-speaker"
                    reasons = _unique(reasons + ["onnx-speaker"])
            except Exception as exc:
                logger.warning("speaker onnx failed, spectral embedding stays: %s", exc)
        return {
            "clone_probability": round(float(clone), 4),
            "liveness_probability": round(float(live), 4),
            "confidence": round(float(conf), 3),
            "reasons": reasons,
            "implementation": "onnx-voice" if model_ran else "heuristic-spectral",
            "speaker_embedding": speaker_embedding or [],
            "speaker_impl": speaker_impl,
        }


class _Missing:
    ready = False

    def score(self, *args, **kwargs):
        return 0.0, ["model_unavailable"]


def _safe(name: str, cls):
    try:
        return cls()
    except Exception as exc:
        logger.warning("%s model unavailable: %s", name, exc)
        return _Missing()


_PIPE: Optional[MediaPipeline] = None


def get_pipeline() -> MediaPipeline:
    global _PIPE
    if _PIPE is None:
        _PIPE = MediaPipeline()
    return _PIPE


def _unique(items: list[str]) -> list[str]:
    seen: set[str] = set()
    out: list[str] = []
    for item in items:
        if not item or item in seen:
            continue
        seen.add(item)
        out.append(item)
    return out
