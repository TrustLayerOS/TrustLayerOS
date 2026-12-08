"""
TrustLayer ML Inference Service

Forensic detectors (deepfake / liveness / voice) plus heuristic
fraud / bot / anomaly scorers. Not trained production CNNs.
"""

from __future__ import annotations

import logging
import os
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import FileResponse, JSONResponse
from fastapi.staticfiles import StaticFiles

from config import (
    legacy_heuristic_path_allowed,
    legacy_heuristics_enabled,
    validate_legacy_heuristics,
    validate_internal_token,
)
from detectors.pipeline import get_pipeline
from routers import inference

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

STATIC_DIR = Path(__file__).resolve().parent / "static"
ML_INTERNAL_TOKEN = os.environ.get("TRUSTLAYER_ML_TOKEN", "").strip()
ENVIRONMENT = os.environ.get("ENVIRONMENT", "development").strip().lower()
ENABLE_DEMO_FLAG = os.environ.get("TRUSTLAYER_ENABLE_DEMO", "").strip().lower() in (
    "1",
    "true",
    "yes",
)
ENABLE_LEGACY_HEURISTICS = legacy_heuristics_enabled(
    os.environ.get("TRUSTLAYER_ENABLE_LEGACY_HEURISTICS", "")
)
def demo_enabled() -> bool:
    """Public /demo is for local demos only — never in production."""
    if ENVIRONMENT == "production":
        return False
    return ENVIRONMENT == "development" or ENABLE_DEMO_FLAG


def cors_origins() -> list[str]:
    raw = os.environ.get("TRUSTLAYER_ML_CORS", "").strip()
    if raw:
        return [o.strip() for o in raw.split(",") if o.strip() and o.strip() != "*"]
    if ENVIRONMENT == "development":
        return [
            "http://localhost:8080",
            "http://127.0.0.1:8080",
            "http://localhost:3000",
            "http://127.0.0.1:3000",
            "http://localhost:8001",
            "http://127.0.0.1:8001",
        ]
    # Staging / production: empty means no browser CORS (API-to-API only).
    return []


@asynccontextmanager
async def lifespan(app: FastAPI):
    validate_internal_token(ENVIRONMENT, ML_INTERNAL_TOKEN)
    validate_legacy_heuristics(ENVIRONMENT, ENABLE_LEGACY_HEURISTICS)
    logger.info("TrustLayer ML service starting up (env=%s demo=%s)", ENVIRONMENT, demo_enabled())
    pipe = get_pipeline()
    logger.info("media models: %s", pipe.status())
    yield
    logger.info("TrustLayer ML service shutting down...")


app = FastAPI(
    title="TrustLayer ML Service",
    description="Internal ML inference service for trust and risk scoring",
    version="0.1.0",
    lifespan=lifespan,
)

_origins = cors_origins()
if _origins:
    app.add_middleware(
        CORSMiddleware,
        allow_origins=_origins,
        allow_methods=["GET", "POST"],
        allow_headers=["*"],
    )


@app.middleware("http")
async def require_internal_token(request, call_next):
    """Shared-secret gate when TRUSTLAYER_ML_TOKEN is set."""
    path = request.url.path
    public = {"/health", "/ready"}
    if path in public:
        return await call_next(request)
    if path == "/demo" or path == "/demo2" or path.startswith("/static"):
        if not demo_enabled():
            return JSONResponse({"error": "demo_disabled", "message": "Media demo is disabled outside development"}, status_code=404)
        return await call_next(request)
    if not legacy_heuristic_path_allowed(path, ENABLE_LEGACY_HEURISTICS):
        return JSONResponse(
            {"error": "legacy_scoring_disabled", "message": "Use the canonical TrustLayerOS scoring API."},
            status_code=404,
        )
    if ML_INTERNAL_TOKEN:
        auth = request.headers.get("x-trustlayer-ml-token") or ""
        if auth != ML_INTERNAL_TOKEN:
            raise HTTPException(status_code=401, detail="unauthorized")
    return await call_next(request)


app.include_router(inference.router, prefix="/ml", tags=["inference"])
if STATIC_DIR.exists() and demo_enabled():
    app.mount("/static", StaticFiles(directory=str(STATIC_DIR)), name="static")

from routers import models as models_router
from routers import training as training_router

app.include_router(models_router.router, prefix="/ml", tags=["models"])
app.include_router(training_router.router, prefix="/ml", tags=["training"])


@app.get("/health")
async def health():
    """Liveness: process is up."""
    return {"status": "ok", "service": "trustlayer-ml", "probe": "liveness", "environment": ENVIRONMENT}


def readiness_payload(status: dict) -> dict:
    """voice: false is degraded. The process is up; the voice file is not."""
    voice_ready = bool(status.get("models", {}).get("voice"))
    return {
        "service": "trustlayer-ml",
        "probe": "readiness",
        **status,
        "status": "ready" if voice_ready else "degraded",
    }


@app.get("/ready")
async def ready():
    """Readiness: models pipeline constructed. Missing Wav2Vec2 is degraded."""
    try:
        pipe = get_pipeline()
        return readiness_payload(pipe.status())
    except Exception as exc:  # noqa: BLE001
        return JSONResponse(
            {"status": "not_ready", "service": "trustlayer-ml", "error": str(exc)},
            status_code=503,
        )


@app.get("/demo")
async def demo_page():
    if not demo_enabled():
        return JSONResponse(
            {"error": "demo_disabled", "message": "Set ENVIRONMENT=development to enable /demo"},
            status_code=404,
        )
    demo = STATIC_DIR / "demo.html"
    if not demo.exists():
        return JSONResponse({"error": "demo.html missing"}, status_code=404)
    return FileResponse(demo)


@app.get("/demo2")
async def demo2_page():
    if not demo_enabled():
        return JSONResponse(
            {"error": "demo_disabled", "message": "Set ENVIRONMENT=development to enable /demo2"},
            status_code=404,
        )
    page = STATIC_DIR / "demo2.html"
    if not page.exists():
        return JSONResponse({"error": "demo2.html missing"}, status_code=404)
    return FileResponse(page)
