"""
TrustLayer ML Inference Service

Forensic detectors (deepfake / liveness / voice) plus heuristic
fraud / bot / anomaly scorers. Not trained production CNNs.
"""

import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from pathlib import Path

from fastapi.responses import FileResponse
from fastapi.staticfiles import StaticFiles

from detectors.pipeline import get_pipeline
from routers import inference

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

STATIC_DIR = Path(__file__).resolve().parent / "static"


@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("TrustLayer ML service starting up...")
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

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # Restrict in production
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(inference.router, prefix="/ml", tags=["inference"])
if STATIC_DIR.exists():
    app.mount("/static", StaticFiles(directory=str(STATIC_DIR)), name="static")

from routers import models as models_router
from routers import training as training_router

app.include_router(models_router.router, prefix="/ml", tags=["models"])
app.include_router(training_router.router, prefix="/ml", tags=["training"])


@app.get("/health")
async def health():
    pipe = get_pipeline()
    return {"status": "ok", "service": "trustlayer-ml", **pipe.status()}


@app.get("/demo")
async def demo_page():
    demo = STATIC_DIR / "demo.html"
    if not demo.exists():
        return {"error": "demo.html missing"}
    return FileResponse(demo)
