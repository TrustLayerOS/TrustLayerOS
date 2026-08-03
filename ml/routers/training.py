"""
ML Training pipeline endpoints.

Covers the training lifecycle:
  data collection → cleaning → feature engineering → training → validation → deployment

No real model weights are trained here — this implements the pipeline
scaffolding so real PyTorch/sklearn models can be plugged in.
"""

from __future__ import annotations

import uuid
from datetime import datetime, timezone
from typing import Any, Literal, Optional

import numpy as np
from fastapi import APIRouter, BackgroundTasks, HTTPException
from pydantic import BaseModel, Field

router = APIRouter()

# ─── In-memory job store (replace with DB in production) ─────────────────────
_TRAINING_JOBS: dict[str, dict] = {}


# ─── Request / Response Models ────────────────────────────────────────────────

class TrainingConfig(BaseModel):
    model_name: str
    version: str
    method: Literal["supervised", "unsupervised"] = "supervised"
    hyperparameters: dict[str, Any] = Field(default_factory=dict)
    """
    Example hyperparameters:
      {"n_estimators": 100, "max_depth": 8, "learning_rate": 0.1}
    """


class TrainingDataset(BaseModel):
    samples: list[dict] = Field(default_factory=list)
    """
    Each sample: {"features": [...float], "label": 0|1, "weight": float (optional)}
    """
    split_ratio: float = Field(default=0.8, ge=0.5, le=0.95)
    """Train/validation split ratio."""


class TrainingJobRequest(BaseModel):
    config: TrainingConfig
    dataset: TrainingDataset


class TrainingJobResponse(BaseModel):
    job_id: str
    model_name: str
    version: str
    status: Literal["queued", "running", "completed", "failed"]
    created_at: str
    completed_at: Optional[str] = None
    metrics: Optional[dict] = None
    error: Optional[str] = None


class FeatureEngineeringRequest(BaseModel):
    raw_signals: list[dict] = Field(default_factory=list)
    """
    Raw signals from the SDK / OS.
    Each: {"type": "device_change", "data": {...}, "timestamp": "..."}
    """
    session_type: str = "user_verification"


class FeatureEngineeringResponse(BaseModel):
    feature_vector: list[float]
    feature_names: list[str]
    feature_count: int


# ─── Endpoints ────────────────────────────────────────────────────────────────

@router.post("/train", response_model=TrainingJobResponse)
async def start_training(
    req: TrainingJobRequest,
    background_tasks: BackgroundTasks,
) -> TrainingJobResponse:
    """
    Start a training job asynchronously.
    
    The job runs in the background and updates its status on completion.
    Poll GET /ml/train/{job_id} to check status.
    """
    job_id = "job_" + str(uuid.uuid4()).replace("-", "")[:16]
    now = datetime.now(timezone.utc).isoformat()

    job: dict = {
        "job_id": job_id,
        "model_name": req.config.model_name,
        "version": req.config.version,
        "status": "queued",
        "created_at": now,
        "completed_at": None,
        "metrics": None,
        "error": None,
        "config": req.config.model_dump(),
        "sample_count": len(req.dataset.samples),
    }
    _TRAINING_JOBS[job_id] = job

    # Run training in background
    background_tasks.add_task(_run_training_job, job_id, req)

    return TrainingJobResponse(**{k: v for k, v in job.items() if k in TrainingJobResponse.model_fields})


@router.get("/train/{job_id}", response_model=TrainingJobResponse)
async def get_training_job(job_id: str) -> TrainingJobResponse:
    """Get the status and results of a training job."""
    job = _TRAINING_JOBS.get(job_id)
    if not job:
        raise HTTPException(status_code=404, detail=f"Job '{job_id}' not found")
    return TrainingJobResponse(**{k: v for k, v in job.items() if k in TrainingJobResponse.model_fields})


@router.get("/train", response_model=list[TrainingJobResponse])
async def list_training_jobs() -> list[TrainingJobResponse]:
    """List all training jobs (most recent first)."""
    jobs = sorted(_TRAINING_JOBS.values(), key=lambda j: j["created_at"], reverse=True)
    return [
        TrainingJobResponse(**{k: v for k, v in j.items() if k in TrainingJobResponse.model_fields})
        for j in jobs
    ]


@router.post("/features/engineer", response_model=FeatureEngineeringResponse)
async def engineer_features(req: FeatureEngineeringRequest) -> FeatureEngineeringResponse:
    """
    Transform raw SDK signals into an ML-ready feature vector.
    
    This is the feature engineering step in the training pipeline.
    """
    features, names = _extract_features(req.raw_signals, req.session_type)
    return FeatureEngineeringResponse(
        feature_vector=features,
        feature_names=names,
        feature_count=len(features),
    )


# ─── Background training simulation ──────────────────────────────────────────

async def _run_training_job(job_id: str, req: TrainingJobRequest) -> None:
    """
    Simulated training pipeline:
      1. Data cleaning
      2. Feature engineering
      3. Train/val split
      4. Model fitting (heuristic simulation)
      5. Validation metrics
      6. Mark complete
    """
    import asyncio
    await asyncio.sleep(0.1)  # simulate async work

    job = _TRAINING_JOBS[job_id]
    job["status"] = "running"

    try:
        samples = req.dataset.samples
        if not samples:
            raise ValueError("No training samples provided")

        # Step 1: Clean data
        clean_samples = [s for s in samples if s.get("features") and s.get("label") is not None]
        if len(clean_samples) < 2:
            raise ValueError("Need at least 2 clean samples")

        # Step 2: Train/val split
        split_idx = int(len(clean_samples) * req.dataset.split_ratio)
        train_samples = clean_samples[:split_idx]
        val_samples = clean_samples[split_idx:] or clean_samples[:1]

        # Step 3: Fit (simulated — compute class statistics)
        labels = np.array([int(s["label"]) for s in train_samples])
        pos_rate = float(np.mean(labels))

        # Step 4: Validate
        val_labels = [int(s["label"]) for s in val_samples]
        val_preds = []
        for s in val_samples:
            feats = np.array(s.get("features", [0.0]), dtype=float)
            score = min(1.0, float(np.mean(np.abs(feats))) * (1.5 if pos_rate > 0.5 else 0.8))
            val_preds.append(1 if score >= 0.5 else 0)

        tp = sum(1 for p, l in zip(val_preds, val_labels) if p == 1 and l == 1)
        fp = sum(1 for p, l in zip(val_preds, val_labels) if p == 1 and l == 0)
        fn = sum(1 for p, l in zip(val_preds, val_labels) if p == 0 and l == 1)
        tn = sum(1 for p, l in zip(val_preds, val_labels) if p == 0 and l == 0)

        precision = tp / (tp + fp) if (tp + fp) > 0 else 0.0
        recall    = tp / (tp + fn) if (tp + fn) > 0 else 0.0
        f1        = (2 * precision * recall / (precision + recall)) if (precision + recall) > 0 else 0.0

        job["status"] = "completed"
        job["completed_at"] = datetime.now(timezone.utc).isoformat()
        job["metrics"] = {
            "train_samples": len(train_samples),
            "val_samples": len(val_samples),
            "precision": round(precision, 4),
            "recall": round(recall, 4),
            "f1_score": round(f1, 4),
            "positive_rate": round(pos_rate, 4),
        }

    except Exception as exc:
        job["status"] = "failed"
        job["error"] = str(exc)
        job["completed_at"] = datetime.now(timezone.utc).isoformat()


def _extract_features(raw_signals: list[dict], session_type: str) -> tuple[list[float], list[str]]:
    """
    Convert raw SDK signals into a numeric feature vector.
    Each signal type contributes specific feature dimensions.
    """
    features: list[float] = []
    names: list[str] = []

    device_changes = 0
    window_switches = 0
    failed_logins = 0
    ai_prob = 0.0
    mouse_events = 0
    keystroke_count = 0
    cadence_variance = 0.5
    vpn_detected = 0
    face_confidence = 0.0
    has_face_match = 0

    for sig in raw_signals:
        sig_type = sig.get("type", "")
        data = sig.get("data", {})

        if sig_type == "device_change":
            device_changes += 1
        elif sig_type == "window_switch":
            window_switches += int(data.get("count", 1))
        elif sig_type == "login_attempt" and not data.get("success", True):
            failed_logins += 1
        elif sig_type == "ai_assistance_signal":
            ai_prob = max(ai_prob, float(data.get("probability", 0.0)))
        elif sig_type == "mouse_activity":
            mouse_events += int(data.get("mouse_movements", 1))
        elif sig_type == "typing_pattern":
            keystroke_count += int(data.get("keystrokes", 0))
            cadence_variance = float(data.get("cadence_variance", 0.5))
        elif sig_type == "face_match_completed":
            face_confidence = float(data.get("confidence", 0.0))
            has_face_match = 1
        elif sig_type in ("suspicious_activity",):
            vpn_detected = int(bool(data.get("vpn_detected", False)))

    # Build feature vector
    pairs = [
        ("device_changes", min(device_changes, 5) / 5.0),
        ("window_switches", min(window_switches, 10) / 10.0),
        ("failed_logins", min(failed_logins, 5) / 5.0),
        ("ai_assistance_probability", ai_prob),
        ("mouse_events_norm", min(mouse_events, 500) / 500.0),
        ("keystroke_count_norm", min(keystroke_count, 1000) / 1000.0),
        ("typing_cadence_variance", cadence_variance),
        ("vpn_detected", float(vpn_detected)),
        ("face_match_done", float(has_face_match)),
        ("face_match_confidence", face_confidence),
        ("session_type_interview", 1.0 if session_type == "interview" else 0.0),
        ("session_type_transaction", 1.0 if session_type == "transaction" else 0.0),
    ]

    for name, val in pairs:
        names.append(name)
        features.append(round(val, 6))

    return features, names
