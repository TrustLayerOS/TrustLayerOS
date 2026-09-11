"""
Model Registry & Evaluation endpoints.

Tracks model versions, performance metrics, canary deployments,
and provides A/B testing traffic routing.
"""

from __future__ import annotations

import json
import os
from datetime import datetime, timezone
from typing import Literal, Optional

import numpy as np
from fastapi import APIRouter, HTTPException
from pydantic import BaseModel, Field

router = APIRouter()

# In-memory fallback removed from the dashboard path.
# Dashboard reads model_registry via TrustLayerOS GET /v1/models.
# This module remains for direct ML-service tooling / evaluate APIs.

# ─── In-memory model registry (legacy; prefer Postgres model_registry) ────────
# Kept so evaluate/traffic endpoints still work when calling the ML service
# directly. Fake polished metrics were removed — entries mirror the DB seed.
_MODEL_REGISTRY: dict[str, list[dict]] = {
    "fraud_detector": [
        {
            "version": "heuristic-0.1.0",
            "status": "research",
            "traffic_weight": 100.0,
            "precision_score": None,
            "recall_score": None,
            "f1_score": None,
            "auc_roc": None,
            "false_pos_rate": None,
            "created_at": "2026-08-01T00:00:00Z",
            "deployed_at": "2026-08-01T12:00:00Z",
        },
    ],
    "bot_detector": [
        {
            "version": "heuristic-0.1.0",
            "status": "research",
            "traffic_weight": 100.0,
            "precision_score": None,
            "recall_score": None,
            "f1_score": None,
            "auc_roc": None,
            "false_pos_rate": None,
            "created_at": "2026-08-01T00:00:00Z",
            "deployed_at": "2026-08-01T12:00:00Z",
        }
    ],
    "deepfake_detector": [
        {
            "version": "forensics-0.1.0",
            "status": "active",
            "traffic_weight": 100.0,
            "precision_score": None,
            "recall_score": None,
            "f1_score": None,
            "auc_roc": None,
            "false_pos_rate": None,
            "created_at": "2026-08-01T00:00:00Z",
            "deployed_at": "2026-08-01T12:00:00Z",
        }
    ],
    "liveness_detector": [
        {
            "version": "forensics-0.1.0",
            "status": "active",
            "traffic_weight": 100.0,
            "precision_score": None,
            "recall_score": None,
            "f1_score": None,
            "auc_roc": None,
            "false_pos_rate": None,
            "created_at": "2026-08-01T00:00:00Z",
            "deployed_at": "2026-08-01T12:00:00Z",
        }
    ],
    "voice_detector": [
        {
            "version": "forensics-0.1.0",
            "status": "active",
            "traffic_weight": 100.0,
            "precision_score": None,
            "recall_score": None,
            "f1_score": None,
            "auc_roc": None,
            "false_pos_rate": None,
            "created_at": "2026-08-01T00:00:00Z",
            "deployed_at": "2026-08-01T12:00:00Z",
        }
    ],
    "anomaly_detector": [
        {
            "version": "heuristic-0.1.0",
            "status": "research",
            "traffic_weight": 100.0,
            "precision_score": None,
            "recall_score": None,
            "f1_score": None,
            "auc_roc": None,
            "false_pos_rate": None,
            "created_at": "2026-08-01T00:00:00Z",
            "deployed_at": "2026-08-01T12:00:00Z",
        }
    ],
}


# ─── Request / Response Models ────────────────────────────────────────────────

class ModelVersion(BaseModel):
    version: str
    status: Literal["staging", "canary", "production", "retired"]
    traffic_weight: float
    precision_score: Optional[float] = None
    recall_score: Optional[float] = None
    f1_score: Optional[float] = None
    auc_roc: Optional[float] = None
    false_pos_rate: Optional[float] = None
    created_at: str
    deployed_at: Optional[str] = None


class ModelListResponse(BaseModel):
    model_name: str
    versions: list[ModelVersion]


class EvaluationRequest(BaseModel):
    """Evaluate a model version against a test dataset (provided as feature rows)."""
    model_name: str
    version: str
    test_samples: list[dict] = Field(default_factory=list)
    """
    Each sample: {"features": [...], "label": 0 or 1}
    """


class EvaluationResult(BaseModel):
    model_name: str
    version: str
    sample_count: int
    precision: float
    recall: float
    f1_score: float
    auc_roc: float
    false_positive_rate: float
    false_negative_rate: float
    evaluated_at: str


class TrafficUpdateRequest(BaseModel):
    model_name: str
    version: str
    traffic_weight: float = Field(ge=0, le=100)


class ModelRegistrationRequest(BaseModel):
    model_name: str
    version: str
    status: Literal["staging", "canary", "production"] = "staging"
    traffic_weight: float = 0.0
    precision_score: Optional[float] = None
    recall_score: Optional[float] = None
    f1_score: Optional[float] = None
    auc_roc: Optional[float] = None


# ─── Endpoints ────────────────────────────────────────────────────────────────

@router.get("/models", response_model=list[ModelListResponse])
async def list_models() -> list[ModelListResponse]:
    """List all registered models and their versions."""
    return [
        ModelListResponse(
            model_name=name,
            versions=[ModelVersion(**v) for v in versions],
        )
        for name, versions in _MODEL_REGISTRY.items()
    ]


@router.get("/models/{model_name}", response_model=ModelListResponse)
async def get_model(model_name: str) -> ModelListResponse:
    """Get all versions of a specific model."""
    versions = _MODEL_REGISTRY.get(model_name)
    if not versions:
        raise HTTPException(status_code=404, detail=f"Model '{model_name}' not found")
    return ModelListResponse(
        model_name=model_name,
        versions=[ModelVersion(**v) for v in versions],
    )


@router.post("/models/register", response_model=ModelVersion)
async def register_model(req: ModelRegistrationRequest) -> ModelVersion:
    """Register a new model version in the registry."""
    now = datetime.now(timezone.utc).isoformat()
    entry = {
        "version": req.version,
        "status": req.status,
        "traffic_weight": req.traffic_weight,
        "precision_score": req.precision_score,
        "recall_score": req.recall_score,
        "f1_score": req.f1_score,
        "auc_roc": req.auc_roc,
        "false_pos_rate": None,
        "created_at": now,
        "deployed_at": None,
    }

    if req.model_name not in _MODEL_REGISTRY:
        _MODEL_REGISTRY[req.model_name] = []

    # Check for duplicate version
    for v in _MODEL_REGISTRY[req.model_name]:
        if v["version"] == req.version:
            raise HTTPException(status_code=409, detail=f"Version {req.version} already exists")

    _MODEL_REGISTRY[req.model_name].append(entry)
    return ModelVersion(**entry)


@router.post("/models/traffic", response_model=dict)
async def update_traffic(req: TrafficUpdateRequest) -> dict:
    """
    Update traffic routing for a model version (canary deployment control).
    
    The total traffic weight across all non-retired versions should sum to 100.
    """
    versions = _MODEL_REGISTRY.get(req.model_name)
    if not versions:
        raise HTTPException(status_code=404, detail="Model not found")

    updated = False
    for v in versions:
        if v["version"] == req.version:
            v["traffic_weight"] = req.traffic_weight
            if req.traffic_weight > 0 and v["status"] == "staging":
                v["status"] = "canary"
            updated = True
            break

    if not updated:
        raise HTTPException(status_code=404, detail="Version not found")

    return {
        "model_name": req.model_name,
        "version": req.version,
        "traffic_weight": req.traffic_weight,
        "updated": True,
    }


@router.post("/models/evaluate", response_model=EvaluationResult)
async def evaluate_model(req: EvaluationRequest) -> EvaluationResult:
    """
    Evaluate a model version against provided test samples.
    
    Each sample needs {"features": [...], "label": 0|1}
    The model scores the features and we compute classification metrics.
    """
    if not req.test_samples:
        raise HTTPException(status_code=400, detail="No test samples provided")

    labels = []
    predictions = []

    for sample in req.test_samples:
        label = int(sample.get("label", 0))
        features = sample.get("features", [])

        # Route to the appropriate model scorer
        score = _score_sample(req.model_name, features)
        pred = 1 if score >= 0.5 else 0

        labels.append(label)
        predictions.append(pred)

    labels_arr = np.array(labels)
    preds_arr = np.array(predictions)

    tp = int(np.sum((preds_arr == 1) & (labels_arr == 1)))
    fp = int(np.sum((preds_arr == 1) & (labels_arr == 0)))
    fn = int(np.sum((preds_arr == 0) & (labels_arr == 1)))
    tn = int(np.sum((preds_arr == 0) & (labels_arr == 0)))

    precision = tp / (tp + fp) if (tp + fp) > 0 else 0.0
    recall    = tp / (tp + fn) if (tp + fn) > 0 else 0.0
    f1        = (2 * precision * recall / (precision + recall)) if (precision + recall) > 0 else 0.0
    fpr       = fp / (fp + tn) if (fp + tn) > 0 else 0.0
    fnr       = fn / (fn + tp) if (fn + tp) > 0 else 0.0

    # Approximate AUC-ROC via trapezoidal rule on a range of thresholds
    auc = _approx_auc(req.model_name, req.test_samples)

    return EvaluationResult(
        model_name=req.model_name,
        version=req.version,
        sample_count=len(req.test_samples),
        precision=round(precision, 4),
        recall=round(recall, 4),
        f1_score=round(f1, 4),
        auc_roc=round(auc, 4),
        false_positive_rate=round(fpr, 4),
        false_negative_rate=round(fnr, 4),
        evaluated_at=datetime.now(timezone.utc).isoformat(),
    )


@router.get("/models/metrics/summary", response_model=dict)
async def metrics_summary() -> dict:
    """Summary of all production model performance metrics."""
    summary = {}
    for model_name, versions in _MODEL_REGISTRY.items():
        prod = next((v for v in versions if v["status"] == "production"), None)
        if prod:
            summary[model_name] = {
                "version": prod["version"],
                "f1_score": prod.get("f1_score"),
                "precision": prod.get("precision_score"),
                "recall": prod.get("recall_score"),
                "auc_roc": prod.get("auc_roc"),
                "false_positive_rate": prod.get("false_pos_rate"),
            }
    return {"models": summary, "count": len(summary)}


# ─── Internal helpers ─────────────────────────────────────────────────────────

def _score_sample(model_name: str, features: list[float]) -> float:
    """Route a feature vector to the appropriate heuristic scorer."""
    if not features:
        return 0.05
    arr = np.array(features, dtype=float)
    mean_val = float(np.mean(np.abs(arr))) if len(arr) > 0 else 0.0

    # Model-specific scoring heuristics
    if "fraud" in model_name:
        return min(1.0, mean_val * 0.8)
    elif "bot" in model_name:
        variance = float(np.var(arr)) if len(arr) > 1 else 0.0
        return min(1.0, (1.0 - min(variance, 1.0)) * 0.7)
    elif "deepfake" in model_name:
        return min(1.0, mean_val * 0.6)
    else:
        return min(1.0, mean_val * 0.5)


def _approx_auc(model_name: str, samples: list[dict]) -> float:
    """Approximate AUC-ROC via threshold sweep."""
    thresholds = np.linspace(0, 1, 20)
    labels = [int(s.get("label", 0)) for s in samples]
    features_list = [s.get("features", []) for s in samples]
    scores = [_score_sample(model_name, f) for f in features_list]

    tprs, fprs = [1.0], [1.0]
    for t in thresholds:
        preds = [1 if s >= t else 0 for s in scores]
        tp = sum(1 for p, l in zip(preds, labels) if p == 1 and l == 1)
        fp = sum(1 for p, l in zip(preds, labels) if p == 1 and l == 0)
        fn = sum(1 for p, l in zip(preds, labels) if p == 0 and l == 1)
        tn = sum(1 for p, l in zip(preds, labels) if p == 0 and l == 0)
        tpr = tp / (tp + fn) if (tp + fn) > 0 else 0.0
        fpr = fp / (fp + tn) if (fp + tn) > 0 else 0.0
        tprs.append(tpr)
        fprs.append(fpr)
    tprs.append(0.0)
    fprs.append(0.0)

    # Trapezoidal integration
    auc = float(np.trapz(tprs, fprs))
    return abs(auc)
