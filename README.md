# TrustLayerOS

The core backend infrastructure for the TrustLayer platform.

TrustLayerOS powers all trust computation, risk analysis, policy execution, event processing, and ML inference that the TrustLayer SDK integrates with.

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

## Getting Started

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

```bash
cd ml
pip install -r requirements.txt
uvicorn main:app --host 0.0.0.0 --port 8001
```

### Or run everything with Docker

```bash
docker-compose up --build
```

---

## API Endpoints

| Method | Path | Description |
|---|---|---|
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

---

## Authentication

All `/v1/*` routes require a `Bearer` token:

```http
Authorization: Bearer tl_public_xxx   # client-side
Authorization: Bearer tl_secret_xxx   # server-side
```

Webhook and policy management require a secret key.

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

## ML Service Endpoints

The ML service runs separately on port `8001`:

| Method | Path | Description |
|---|---|---|
| `POST` | `/ml/deepfake` | Deepfake detection |
| `POST` | `/ml/fraud` | Fraud probability |
| `POST` | `/ml/bot` | Bot detection |
| `POST` | `/ml/anomaly` | Anomaly detection |
| `GET` | `/health` | Health check |

---

## License

MIT
