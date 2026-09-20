# TrustLayerOS

The core backend for TrustLayer — sessions, evaluate, policy, and the laptop ML demo.

> TrustLayer is the API apps call to know if the other side is a real human — not a deepfake, bot, or synthetic identity — without forcing users to give up privacy.

**Built:** `POST /v1/evaluate` returns `human_probability`, `deepfake_risk`, `integrity_score`, `recommendation`, and interview / deepfake / bot module blocks.

**Partial:** ONNX deepfake / liveness / voice (uncalibrated OSS). Interview and bot are event heuristics.

**Planned / heuristic-only:** fraud, anomaly, agent, marketplace. Those are **not** production ML.

---

## Architecture

```
SDK / API Clients
       ↓
  API Gateway (Go/Gin)
       ↓
  ┌──────────────────────────────────┐
  │  Sessions  Events   Trust/Risk   │
  │  Service   Service  Engine       │
  └──────────────────────────────────┘
       ↓
  Redis Streams (event queue)
       ↓
  Event Worker (Go)
       ↓
  ML Inference Service (Python/FastAPI)
       ↓
  PostgreSQL + Redis + ClickHouse
```

---

## Tech Stack

| Component | Technology |
|---|---|
| API Server | Go 1.22, Gin |
| Event Worker | Go 1.22 |
| ML Service | Python 3.11, FastAPI |
| Database | PostgreSQL 16 |
| Cache / Streams | Redis 7 |
| Analytics | ClickHouse |
| Containerization | Docker + docker-compose |

---

## Project Structure

```
TrustLayerOS/
├── cmd/
│   ├── api/            # API server entry point
│   └── worker/         # Event processor entry point
├── internal/
│   ├── api/            # HTTP handlers, middleware, router
│   ├── auth/           # API key validation, JWT
│   ├── config/         # Environment config
│   ├── db/             # PostgreSQL connection
│   ├── domain/         # Core domain types
│   ├── engine/
│   │   ├── trust/      # Trust score calculator
│   │   ├── risk/       # Risk score calculator
│   │   └── policy/     # Policy evaluation engine
│   ├── events/         # Event ingestion + processing
│   ├── modules/        # Shield modules (fraud, bot, interview, deepfake, anomaly)
│   ├── reputation/     # Entity reputation system
│   ├── session/        # Session lifecycle
│   └── webhook/        # Webhook delivery
├── ml/                 # Python ML inference service
├── migrations/         # PostgreSQL migrations
├── docker-compose.yml
├── Dockerfile
└── .env.example
```

---

## Laptop media demo

Live webcam + mic against the ONNX detectors (deepfake, face liveness, voice clone). Runs on this machine — no cloud models, and **no Go API / Postgres** required.

### One command (Windows)

From `TrustLayerOS`:

```powershell
powershell -ExecutionPolicy Bypass -File ml\run_demo.ps1
```

The script creates `ml/.venv`, installs deps, downloads ONNX weights into `ml/models/`, opens the browser, and starts uvicorn.

### Manual

```powershell
cd ml
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r requirements.txt
.\.venv\Scripts\python.exe download_models.py
.\.venv\Scripts\python.exe -m uvicorn main:app --host 127.0.0.1 --port 8001
```

Then open **http://127.0.0.1:8001/demo** (hard-refresh with Ctrl+F5 if the page looks stale).

Health + which models loaded: **http://127.0.0.1:8001/health**

### What to do on the page

1. Allow camera and microphone, click **Start camera**.
2. Sit in good light, face the camera.
3. **Run all tests** — or Deepfake / Liveness / Voice on their own.
4. For liveness: **look left and hold**, **look right and hold**, then **blink twice**.
5. For voice: speak normally for about two seconds.
6. Optional: hold a phone screen up to the webcam — liveness should fail (replay).

| Card | Green means | Notes |
|---|---|---|
| Face authenticity | High % **real** | Headline is *realness*, not deepfake risk. A live person is typically ~80%+ real. |
| Face liveness | **pass** | MiniFASNet silent anti-spoof + head-turn / blink. |
| Voice authenticity | High % **live** | Headline is *live voice*; clone risk is in the subtitle. |

First CPU inference can take several seconds (ViT + Wav2Vec2). Later calls are faster. Weights are ~700 MB total (`deepfake_vit.onnx`, `voice_wav2vec2.onnx`, MiniFASNet, YuNet) and are gitignored.

Python 3.11+ (3.14 works with the unpinned wheels in `ml/requirements.txt`). GPU is optional; the demo defaults to `CPUExecutionProvider` if CUDA/DirectML is not installed.

---

## Full stack (API + worker)

The Go API, worker, and databases are **not** needed for the laptop demo above.

### 1. Configure environment

```bash
cp .env.example .env
# Edit .env with your secrets
```

### 2. Start infrastructure

```bash
docker-compose up postgres redis clickhouse
```

### 3. Run database migrations

```bash
psql $DATABASE_URL -f migrations/001_initial.sql
# …then 003, 004, 005, and for privacy / soft-uniqueness:
psql $DATABASE_URL -f migrations/006_privacy_uniqueness.sql
```

### 4. Start the API server

```bash
go run ./cmd/api
```

### 5. Start the event worker

```bash
go run ./cmd/worker
```

### 6. Start the ML service

Same process as the laptop demo (venv + `download_models.py` + uvicorn on port `8001`). The API talks to it at that address.

### Or run everything with Docker

```bash
docker compose up --build
```

Then: API `http://127.0.0.1:8080/health`, ML demo `http://127.0.0.1:8001/demo`, dashboard `http://127.0.0.1:3000`.

Dev demo key (never use in production): `tl_public_demodemo12DEADBEEF00000001`.

Compose mounts Postgres `001` + `003` + `004`, ClickHouse `002`, and healthchecks api / ml / dashboard.

### Production hardening

| Topic | Doc |
|---|---|
| Secret hygiene & rotation | [`docs/ops/secrets.md`](docs/ops/secrets.md) |
| TLS / deploy | [`docs/ops/deploy.md`](docs/ops/deploy.md) |
| Backup & restore drill | [`docs/ops/backup-restore.md`](docs/ops/backup-restore.md) |
| SLOs & load test | [`docs/ops/slo.md`](docs/ops/slo.md) |
| Incident runbook | [`docs/ops/incident-runbook.md`](docs/ops/incident-runbook.md) |
| Status endpoint | `GET /status` · [`docs/ops/status.md`](docs/ops/status.md) |

Probes: `GET /health` (liveness) · `GET /ready` (Postgres + Redis) · `GET /status` (component map).

```bash
go run ./scripts/loadtest -base http://127.0.0.1:8080 -key "$TRUSTLAYER_LOADTEST_KEY" -rps 50 -dur 30s -burst 200
```

`ENVIRONMENT=production` refuses weak/`changeme` secrets, requires `CORS_ORIGINS` (no `*`), and never seeds demo keys or serves ML `/demo`.

---

## API Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Liveness probe |
| `GET` | `/ready` | Readiness (Postgres + Redis) |
| `GET` | `/status` | Component status + SLO targets |
| `POST` | `/v1/sessions` | Create a trust session |
| `GET` | `/v1/sessions/:id` | Get session details |
| `POST` | `/v1/sessions/:id/complete` | Complete and finalize session |
| `POST` | `/v1/events` | Ingest a trust event |
| `POST` | `/v1/events/batch` | Ingest up to 100 events |
| `GET` | `/v1/trust/:session_id` | Get trust score |
| `GET` | `/v1/risk/:session_id` | Get risk score |
| `POST` | `/v1/evaluate` | Full evaluation |
| `POST` | `/v1/webhooks` | Register webhook endpoint |
| `GET` | `/v1/webhooks` | List webhooks |
| `DELETE` | `/v1/webhooks/:id` | Delete webhook |
| `POST` | `/v1/policies` | Create custom policy |
| `GET` | `/v1/policies` | List policies |
| `GET` | `/health` | Health check |
| `GET` | `/v1/platform/overview` | HQ: all-tenant insights (JWT + `platform_admin`) |
| `GET` | `/v1/platform/tenants` | HQ: list organizations |
| `GET` | `/v1/platform/sessions` | HQ: sessions across tenants |
| `GET` | `/v1/platform/events` | HQ: events (media blobs redacted) |
| `GET` | `/v1/platform/users` | HQ: console users |
| `GET` | `/v1/platform/logs` | HQ: audit logs |

---

## Authentication

All `/v1/*` routes require a `Bearer` token:

```http
Authorization: Bearer tl_public_xxx   # client-side
Authorization: Bearer tl_secret_xxx   # server-side
```

Webhook and policy management require a secret key.

**Platform HQ** (`http://localhost:3000/platform`) is a separate operator surface. It lists every tenant, plus cross-org sessions, console users, events, and audit logs. Tenant API keys cannot open it — only a console user with `platform_admin`. Grant access with `TRUSTLAYER_PLATFORM_ADMINS=you@company.com`. In local development, the first signup is granted automatically after the API restarts.

---

## Trust Score Response

```json
{
  "trust_score": 91.0,
  "confidence": 0.85,
  "status": "very_trusted",
  "reasons": ["Identity verified", "Trusted device", "Normal behavioral patterns"],
  "components": {
    "identity_score": 95.0,
    "device_score": 90.0,
    "behavior_score": 88.0,
    "network_score": 100.0,
    "reputation_score": 75.0,
    "risk_penalty": 0.0
  }
}
```

## Risk Score Response

```json
{
  "risk_score": 12.0,
  "level": "low",
  "factors": ["no_significant_risk"],
  "confidence": 0.82,
  "primary_factors": []
}
```

---

## ML service

Runs on port `8001`. Browser demo: `GET /demo`.

| Method | Path | Description |
|---|---|---|
| `GET` | `/demo` | Laptop camera / mic demo page |
| `GET` | `/health` | Process + which ONNX models loaded |
| `POST` | `/ml/deepfake` | Face crop → ViT real vs deepfake (`image_b64`) |
| `POST` | `/ml/liveness` | MiniFASNet replay check + challenge motion |
| `POST` | `/ml/voice` | Wav2Vec2 clone vs live (`audio_pcm` or `audio_b64`) |
| `POST` | `/ml/analyze` | One-shot deepfake + liveness + voice |
| `POST` | `/ml/fraud` | Heuristic fraud probability |
| `POST` | `/ml/bot` | Heuristic bot detection |
| `POST` | `/ml/anomaly` | Heuristic anomaly detection |

Vision / voice models (downloaded by `ml/download_models.py`):

| File | Role |
|---|---|
| `face_yunet.onnx` | Face box |
| `deepfake_vit.onnx` | ViT Deep-Fake-Detector-v2 (labels: Realism / Deepfake) |
| `minifasnet_v2.onnx` | Silent anti-spoof (primary) |
| `minifasnet_v1se.onnx` | Silent anti-spoof (weak second vote) |
| `voice_wav2vec2.onnx` | Wav2Vec2-XLSR anti-spoof |

`POST /ml/deepfake` and `/ml/liveness` accept JPEG `image_b64` (data-URL or raw). `/ml/voice` accepts `audio_pcm` + `sample_rate` from the browser, or WAV `audio_b64`. Fraud / bot / anomaly stay heuristic until later phases.

---

## License

MIT
