"""Media inference and explicitly gated legacy heuristic endpoints."""

from typing import Optional

from fastapi import APIRouter
from pydantic import BaseModel, Field

from detectors.forensics import score_video
from detectors.pipeline import get_pipeline
from detectors.voice import score_voice

router = APIRouter()


# ─── Request / Response Models ────────────────────────────────────────────────


class DeepfakeRequest(BaseModel):
    session_id: str = ""
    audio_features: list[float] = Field(default_factory=list)
    video_features: list[float] = Field(default_factory=list)
    image_b64: str = ""
    audio_b64: str = ""
    audio_pcm: list[float] = Field(default_factory=list)
    sample_rate: int = 16000


class DeepfakeResponse(BaseModel):
    deepfake_probability: float
    confidence: float
    status: str  # likely_real | suspicious | likely_deepfake
    replay_risk: float = 0
    temporal_risk: float = 0
    lip_sync_risk: float = 0
    reasons: list[str] = Field(default_factory=list)
    implementation: str = "forensics-0.1.0"


class FraudRequest(BaseModel):
    session_id: str = ""
    signals: dict = Field(default_factory=dict)
    """
    Expected signal keys (all optional):
      device_age_days: int
      new_device: bool
      failed_logins: int
      vpn_detected: bool
      tor_detected: bool
      transaction_amount: float
      account_age_days: int
      location_changed: bool
    """


class FraudResponse(BaseModel):
    fraud_probability: float
    risk_factors: list[str]
    confidence: float
    implementation: str = "legacy-heuristic"


class BotRequest(BaseModel):
    session_id: str = ""
    behavior_signals: dict = Field(default_factory=dict)
    """
    Expected signal keys (all optional):
      mouse_events: int
      keystroke_events: int
      avg_typing_speed: float       (chars/sec)
      cadence_variance: float       (0=perfect, 1=very human)
      velocity_variance: float
      automation_framework: bool
      session_duration_ms: int
    """


class BotResponse(BaseModel):
    bot_probability: float
    human_probability: float
    is_bot: bool
    confidence: float
    signals: list[str]
    implementation: str = "legacy-heuristic"


class AnomalyRequest(BaseModel):
    session_id: str = ""
    current_behavior: dict = Field(default_factory=dict)
    baseline: Optional[dict] = None
    """
    Behavior dict keys (all optional):
      login_time_hour: int          (0-23)
      device_id: str
      country_code: str
      transaction_count: int
      avg_transaction_amount: float
    """


class AnomalyResponse(BaseModel):
    anomaly_score: float
    is_anomaly: bool
    deviations: list[str]
    confidence: float
    implementation: str = "legacy-heuristic"


class LivenessRequest(BaseModel):
    session_id: str = ""
    challenge: str = ""
    motion: dict = Field(default_factory=dict)
    video_features: list[float] = Field(default_factory=list)
    passed_client: bool = False
    image_b64: str = ""


class LivenessResponse(BaseModel):
    liveness_score: float
    passed: bool
    replay_risk: float
    confidence: float
    reasons: list[str]
    implementation: str = "forensics-0.1.0"
    face_found: bool = False


class FaceMatchRequest(BaseModel):
    session_id: str = ""
    reference_b64: str = ""
    probe_b64: str = ""


class FaceMatchResponse(BaseModel):
    face_found: bool
    similarity: Optional[float] = None
    matched: Optional[bool] = None
    reasons: list[str] = Field(default_factory=list)
    implementation: str = "crop-grid-0.1"


class VoiceRequest(BaseModel):
    session_id: str = ""
    audio_features: list[float] = Field(default_factory=list)
    audio_b64: str = ""
    audio_pcm: list[float] = Field(default_factory=list)
    sample_rate: int = 16000


class AnalyzeRequest(BaseModel):
    session_id: str = ""
    image_b64: str = ""
    audio_b64: str = ""
    audio_pcm: list[float] = Field(default_factory=list)
    sample_rate: int = 16000
    challenge: str = ""
    motion: dict = Field(default_factory=dict)
    passed_client: bool = False
    video_features: list[float] = Field(default_factory=list)
    audio_features: list[float] = Field(default_factory=list)


class VoiceResponse(BaseModel):
    clone_probability: float
    liveness_probability: float
    confidence: float
    reasons: list[str]
    implementation: str = "forensics-0.1.0"
    speaker_embedding: list[float] = Field(default_factory=list)
    speaker_impl: str = ""


# ─── Endpoints ────────────────────────────────────────────────────────────────


@router.post("/deepfake", response_model=DeepfakeResponse)
async def detect_deepfake(req: DeepfakeRequest) -> DeepfakeResponse:
    """Detect whether media is synthetic/manipulated."""
    pipe = get_pipeline()
    out = pipe.score_deepfake(
        image_b64=req.image_b64,
        video_features=req.video_features,
        audio_features=req.audio_features,
        audio_b64=req.audio_b64,
        audio_pcm=req.audio_pcm,
        sample_rate=req.sample_rate,
    )
    return DeepfakeResponse(
        deepfake_probability=out["deepfake_probability"],
        confidence=out["confidence"],
        status=out["status"],
        replay_risk=out["replay_risk"],
        temporal_risk=float(out.get("temporal_risk") or 0),
        lip_sync_risk=float(out.get("lip_sync_risk") or 0),
        reasons=out["reasons"],
        implementation=out["implementation"],
    )


@router.post("/liveness", response_model=LivenessResponse)
async def detect_liveness(req: LivenessRequest) -> LivenessResponse:
    """Challenge-response liveness + MiniFASNet replay check."""
    pipe = get_pipeline()
    out = pipe.score_liveness_req(
        challenge=req.challenge,
        motion=req.motion,
        video_features=req.video_features,
        passed_client=req.passed_client,
        image_b64=req.image_b64,
    )
    return LivenessResponse(
        liveness_score=out["liveness_score"],
        passed=out["passed"],
        replay_risk=out["replay_risk"],
        confidence=out["confidence"],
        reasons=out["reasons"],
        implementation=out["implementation"],
        face_found=bool(out.get("face_found", False)),
    )


@router.post("/face-match", response_model=FaceMatchResponse)
async def match_face(req: FaceMatchRequest) -> FaceMatchResponse:
    """Compare a consented reference portrait to a live liveness crop."""
    from detectors.face_match import match_images

    out = match_images(req.reference_b64, req.probe_b64)
    return FaceMatchResponse(
        face_found=bool(out["face_found"]),
        similarity=out.get("similarity"),
        matched=out.get("matched"),
        reasons=out.get("reasons") or [],
        implementation=out.get("implementation") or "crop-grid-0.1",
    )


@router.post("/voice", response_model=VoiceResponse)
async def detect_voice(req: VoiceRequest) -> VoiceResponse:
    """Clone vs live voice from waveform and/or spectral features."""
    pipe = get_pipeline()
    out = pipe.score_voice(
        audio_features=req.audio_features,
        audio_b64=req.audio_b64,
        audio_pcm=req.audio_pcm,
        sample_rate=req.sample_rate,
    )
    return VoiceResponse(
        clone_probability=out["clone_probability"],
        liveness_probability=out["liveness_probability"],
        confidence=out["confidence"],
        reasons=out["reasons"],
        implementation=out["implementation"],
        speaker_embedding=out.get("speaker_embedding") or [],
        speaker_impl=out.get("speaker_impl") or "",
    )


@router.post("/analyze")
async def analyze_media(req: AnalyzeRequest) -> dict:
    """One-shot demo endpoint: deepfake + liveness + voice from a frame and clip."""
    pipe = get_pipeline()
    deepfake = pipe.score_deepfake(
        image_b64=req.image_b64,
        video_features=req.video_features,
        audio_features=req.audio_features,
        audio_b64=req.audio_b64,
        audio_pcm=req.audio_pcm,
        sample_rate=req.sample_rate,
    )
    liveness = pipe.score_liveness_req(
        challenge=req.challenge,
        motion=req.motion,
        video_features=req.video_features,
        passed_client=req.passed_client,
        image_b64=req.image_b64,
    )
    voice = pipe.score_voice(
        audio_features=req.audio_features,
        audio_b64=req.audio_b64,
        audio_pcm=req.audio_pcm,
        sample_rate=req.sample_rate,
    )
    return {
        "deepfake": deepfake,
        "liveness": liveness,
        "voice": voice,
        "status": pipe.status(),
    }


class SessionEvaluateRequest(AnalyzeRequest):
    extra_events: list[dict] = Field(default_factory=list)
    scene: str = ""


@router.post("/evaluate", deprecated=True)
async def session_evaluate(req: SessionEvaluateRequest) -> dict:
    """Laptop stand-in for POST /v1/evaluate when the Go API is not running."""
    analyzed = await analyze_media(req)
    df = analyzed["deepfake"]
    lv = analyzed["liveness"]
    vo = analyzed["voice"]
    events = list(req.extra_events)
    window_switches = sum(1 for e in events if e.get("type") == "window_switch")
    mouse = sum(1 for e in events if e.get("type") == "mouse_activity")
    typing = sum(1 for e in events if e.get("type") == "typing_pattern")

    identity = 0.55
    if lv.get("passed"):
        identity = min(1.0, identity + 0.18)
    else:
        identity = max(0.0, identity - 0.35)
    identity = max(0.0, identity - window_switches * 0.08)
    integrity = round(identity * 100, 1)

    bot_score = 0.05
    if mouse == 0 and len(events) >= 5:
        bot_score += 0.20
    if typing == 0 and req.scene == "bot":
        bot_score += 0.15
    human_bot = max(0.0, 1.0 - bot_score)
    real_media = 1.0 - float(df.get("deepfake_probability") or 0)
    human = human_bot * 0.40 + identity * 0.35 + real_media * 0.25
    if not lv.get("passed") and (req.challenge or req.scene == "replay"):
        human = min(human, 0.35)
    if req.scene == "bot" and mouse == 0:
        human = min(human, 0.42)

    rec = "allow"
    reasons = list(df.get("reasons") or []) + list(lv.get("reasons") or [])
    if float(df.get("deepfake_probability") or 0) >= 0.60:
        rec = "block"
        reasons.append("deepfake_risk")
    elif human < 0.45:
        rec = "verify"
        reasons.append("low_human_probability")
    elif integrity < 65:
        rec = "review"
        reasons.append("low_integrity")

    return {
        "session_id": req.session_id or "demo",
        "human_probability": round(human, 3),
        "deepfake_risk": round(float(df.get("deepfake_probability") or 0), 4),
        "integrity_score": integrity,
        "recommendation": rec,
        "reasons": reasons,
        "confidence": 0.7,
        "modules": {
            "deepfake": df,
            "liveness": lv,
            "voice": vo,
            "bot": {"bot_probability": round(bot_score, 3), "human_probability": round(human_bot, 3)},
        },
        "source": "ml-evaluate-fallback",
    }


@router.post("/fraud", response_model=FraudResponse, deprecated=True)
async def detect_fraud(req: FraudRequest) -> FraudResponse:
    """Detect fraud probability from session signals."""
    prob, factors = _model_fraud(req.signals)
    confidence = _feature_confidence(len(req.signals), min_for_high=5)

    return FraudResponse(
        fraud_probability=round(prob, 4),
        risk_factors=factors,
        confidence=round(confidence, 3),
    )


@router.post("/bot", response_model=BotResponse, deprecated=True)
async def detect_bot(req: BotRequest) -> BotResponse:
    """Detect whether the session is driven by a bot."""
    bot_prob, signals = _model_bot(req.behavior_signals)
    confidence = _feature_confidence(len(req.behavior_signals), min_for_high=5)
    is_bot = bot_prob >= 0.60

    return BotResponse(
        bot_probability=round(bot_prob, 4),
        human_probability=round(1.0 - bot_prob, 4),
        is_bot=is_bot,
        confidence=round(confidence, 3),
        signals=signals,
    )


@router.post("/anomaly", response_model=AnomalyResponse, deprecated=True)
async def detect_anomaly(req: AnomalyRequest) -> AnomalyResponse:
    """Detect behavioral anomalies compared to baseline."""
    score, deviations = _model_anomaly(req.current_behavior, req.baseline or {})
    confidence = 0.75 if req.baseline else 0.50

    return AnomalyResponse(
        anomaly_score=round(score, 2),
        is_anomaly=score >= 40.0,
        deviations=deviations,
        confidence=confidence,
    )


# ─── Model Implementations ────────────────────────────────────────────────────
# Fraud / bot / anomaly: heuristic placeholders until Phase 7.
# Deepfake / liveness / voice: detectors/ (forensic), not these functions.


def _model_deepfake(
    video_features: list[float], audio_features: list[float]
) -> float:
    """Back-compat wrapper — prefer score_video / score_voice."""
    video_prob, replay, _ = score_video(video_features)
    clone = 0.0
    if audio_features:
        clone, _, _ = score_voice(audio_features)
    return min(1.0, max(video_prob, replay * 0.85, clone * 0.9))


def _model_fraud(signals: dict) -> tuple[float, list[str]]:
    """
    Heuristic fraud scorer.
    Real model: gradient boosted trees on tabular features.
    """
    score = 0.05
    factors: list[str] = []

    if signals.get("new_device"):
        score += 0.20
        factors.append("new_device")

    device_age = signals.get("device_age_days", 999)
    if isinstance(device_age, (int, float)) and device_age < 7:
        score += 0.15
        factors.append("very_new_device")

    failed_logins = signals.get("failed_logins", 0)
    if isinstance(failed_logins, (int, float)) and failed_logins >= 3:
        score += min(0.30, failed_logins * 0.08)
        factors.append("multiple_failed_logins")

    if signals.get("vpn_detected"):
        score += 0.12
        factors.append("vpn_detected")

    if signals.get("tor_detected"):
        score += 0.35
        factors.append("tor_network")

    if signals.get("location_changed"):
        score += 0.10
        factors.append("location_change")

    amount = signals.get("transaction_amount", 0)
    if isinstance(amount, (int, float)) and amount > 5000:
        score += 0.10
        factors.append("high_value_transaction")

    account_age = signals.get("account_age_days", 999)
    if isinstance(account_age, (int, float)) and account_age < 3:
        score += 0.20
        factors.append("new_account")

    return min(1.0, score), factors


def _model_bot(behavior: dict) -> tuple[float, list[str]]:
    """
    Heuristic bot scorer based on behavioral signals.
    Real model: LSTM on interaction event sequences.
    """
    score = 0.05
    signals: list[str] = []

    if behavior.get("automation_framework"):
        score += 0.60
        signals.append("automation_framework_detected")

    cadence_var = behavior.get("cadence_variance", 0.5)
    if isinstance(cadence_var, (int, float)):
        if cadence_var < 0.02:
            score += 0.40
            signals.append("perfect_typing_cadence")
        elif cadence_var < 0.1:
            score += 0.15
            signals.append("low_typing_variance")

    velocity_var = behavior.get("velocity_variance", 0.5)
    if isinstance(velocity_var, (int, float)):
        if velocity_var < 0.02:
            score += 0.30
            signals.append("uniform_mouse_velocity")

    mouse_events = behavior.get("mouse_events", 0)
    session_ms = behavior.get("session_duration_ms", 1)
    if isinstance(mouse_events, (int, float)) and isinstance(session_ms, (int, float)):
        if session_ms > 10000 and mouse_events == 0:
            score += 0.25
            signals.append("no_mouse_activity")

    avg_speed = behavior.get("avg_typing_speed", 5.0)
    if isinstance(avg_speed, (int, float)) and avg_speed > 15:
        # >15 chars/sec is superhuman
        score += 0.20
        signals.append("superhuman_typing_speed")

    return min(1.0, score), signals


def _model_anomaly(current: dict, baseline: dict) -> tuple[float, list[str]]:
    """
    Heuristic anomaly scorer comparing current behavior to baseline.
    Real model: Isolation Forest or autoencoder on behavioral features.
    """
    if not baseline:
        # No baseline — low anomaly score (can't compare)
        return 10.0, []

    score = 0.0
    deviations: list[str] = []

    # Login time deviation
    cur_hour = current.get("login_time_hour")
    base_hour = baseline.get("login_time_hour")
    if isinstance(cur_hour, (int, float)) and isinstance(base_hour, (int, float)):
        diff = min(abs(cur_hour - base_hour), 24 - abs(cur_hour - base_hour))
        if diff > 8:
            score += 20.0
            deviations.append("unusual_login_time")

    # Device change
    if current.get("device_id") and baseline.get("device_id"):
        if current["device_id"] != baseline["device_id"]:
            score += 25.0
            deviations.append("new_device")

    # Location change
    if current.get("country_code") and baseline.get("country_code"):
        if current["country_code"] != baseline["country_code"]:
            score += 30.0
            deviations.append("geographic_anomaly")

    # Transaction volume spike
    cur_txn = current.get("transaction_count", 0)
    base_txn = baseline.get("transaction_count", 1)
    if isinstance(cur_txn, (int, float)) and isinstance(base_txn, (int, float)) and base_txn > 0:
        ratio = cur_txn / base_txn
        if ratio > 5:
            score += 20.0
            deviations.append("transaction_volume_spike")

    return min(100.0, score), deviations


def _feature_confidence(n_features: int, min_for_high: int = 10) -> float:
    """Returns confidence score based on how many features were provided."""
    if n_features == 0:
        return 0.40
    if n_features < min_for_high // 2:
        return 0.60
    if n_features < min_for_high:
        return 0.75
    return 0.90
