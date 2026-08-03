"""
TrustLayer ML Inference Service

FastAPI service that provides ML model inference for:
- Deepfake detection
- Fraud detection
- Bot detection
- Anomaly detection

Models use heuristic implementations now; real trained models
can be plugged in by replacing the _predict_* functions.
"""

import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from routers import inference

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("TrustLayer ML service starting up...")
    yield
    logger.info("TrustLayer ML service shutting down...")


app = FastAPI(
    title="TrustLayer ML Service",
    description="Internal ML inference service for trust and risk scoring",
    version="0.1.0",
    lifespan=lifespan,
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # Restrict in production
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(inference.router, prefix="/ml", tags=["inference"])

from routers import models as models_router
from routers import training as training_router

app.include_router(models_router.router, prefix="/ml", tags=["models"])
app.include_router(training_router.router, prefix="/ml", tags=["training"])


@app.get("/health")
async def health():
    return {"status": "ok", "service": "trustlayer-ml"}
