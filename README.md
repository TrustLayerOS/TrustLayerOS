# TrustLayerOS

**The TrustLayer backend — session-risk signals as an API.**

TrustLayerOS evaluates available session signals under configured policies. Applications call `POST /v1/evaluate` and receive a recommendation: `allow` · `monitor` · `verify` · `review` · `restrict` · `block`. Scores depend on the signals and model versions available; they are not proof of identity or personhood.

It is **not** a KYC document checker, a CAPTCHA, or a global proof-of-personhood network. It scores **this session’s signals** — camera, microphone, behavior, device, and network — under consent and retention controls.

```
Your app / TrustLayer SDK
        │  Bearer tl_public_… or tl_secret_…
        ▼
┌─────────────────── TrustLayerOS ───────────────────┐
│  API (Go/Gin)  →  modules + policy  →  Postgres    │
│       │                 │                          │
│       ▼                 ▼                          │
│  Redis Streams    ML service (Python/ONNX)         │
│       │                                            │
│       ▼                                            │
│  Worker (rescoring)  →  ClickHouse analytics       │
└────────────────────────────────────────────────────┘
        │
        ▼
  Dashboard (Next.js) · Webhooks · Model registry
```

| | |
|---|---|
| **Module** | `github.com/trustlayer/trustlayeros` |
| **License** | MIT |
| **Go** | 1.27+ |
| **Status** | Pilot-stage stack · media models are OSS ONNX · tabular bot/fraud/anomaly are supervised v0 on labeled fixtures |

---

## Table of contents

1. [What you get](#what-you-get)
2. [Architecture](#architecture)
3. [Trust modules](#trust-modules)
4. [Repository layout](#repository-layout)
5. [Quick start](#quick-start)
6. [HTTP API](#http-api)
7. [Evaluation contract](#evaluation-contract)
8. [Configuration](#configuration)
9. [Dashboard](#dashboard)
10. [ML service](#ml-service)
11. [Model ops & calibration](#model-ops--calibration)
12. [Security & privacy](#security--privacy)
13. [Operations](#operations)
14. [Testing & CI](#testing--ci)
15. [Honesty & maturity](#honesty--maturity)
16. [Related repositories](#related-repositories)

---

## What you get

| Capability | Description |
|---|---|
| **Session lifecycle** | Create, stream events into, evaluate, and complete authenticity sessions |
| **Multi-signal scoring** | Behavior, device, network, interview integrity, deepfake / liveness / voice, bot, fraud, anomaly |
| **Policy decisions** | Org policies + shared threshold table → allow / verify / block |
| **Model registry** | Version status, calibration notes, shadow scoring, rollback without code deploy |
| **Compliance** | Consent, retention worker, DSAR export/delete, audit log |
| **Tenant console** | Next.js dashboard for sessions, alerts, policies, webhooks, models, team |
| **Platform HQ** | Cross-tenant operator views (`platform_admin`) |
| **Laptop media demo** | FastAPI `/demo` for webcam + voice deepfake scenes (development only) |

**Primary decision endpoint**

```http
POST /v1/evaluate
Authorization: Bearer tl_secret_…
Content-Type: application/json

{ "session_id": "sess_…", "modules": ["interview", "deepfake", "bot"] }
```

```json
{
  "session_id": "sess_…",
  "human_probability": 0.84,
  "deepfake_risk": 0.18,
  "integrity_score": 78,
  "recommendation": "allow",
  "reasons": ["…"],
  "confidence": 0.71,
  "modules": { "bot": {}, "deepfake": {}, "interview": {} },
  "field_provenance": [
    { "field": "human_probability", "source": "blend", "note": "…" }
  ]
}
```

---

## Architecture

### System context

| Layer | Responsibility |
|---|---|
| **Clients** | [TrustLayerSDK](../TrustLayerSDK), dashboard, demo HTML, partner backends |
| **API** | Auth, RBAC, sessions, events, evaluate, webhooks, compliance (`cmd/api`) |
| **Worker** | Consumes Redis streams, rescored analytics, retention jobs (`cmd/worker`) |
| **ML** | ONNX deepfake / liveness / voice inference (`ml/`, FastAPI `:8001`) |
| **Data** | PostgreSQL (system of record), Redis (streams + cache), ClickHouse (analytics) |

### Request path — `POST /v1/evaluate`

Implemented in `internal/engine/evaluate/service.go`:

```
1. Load session + events (+ optional reputation)
2. Trust scorer  →  domain.TrustScore
3. Risk scorer   →  domain.RiskScore
4. modules.Runner → interview / deepfake / bot / fraud / anomaly / spam / agent
5. Soft uniqueness (org-scoped repeat-attacker signals; never global iris/personhood)
6. policy.Engine  → action from signals + calibration thresholds
7. BuildResult    → public EvaluationResult (+ field_provenance, optional shadow_scores)
8. Persist scores on session; emit analytics / webhooks as configured
```

Default modules when the client omits `modules`: **`interview`**, **`deepfake`**, **`bot`**.

### Authn / authz

| Credential | Use |
|---|---|
| `tl_public_…` | Browser / SDK clients — sessions, events, evaluate |
| `tl_secret_…` | Server — keys, webhooks, policies, compliance |
| User JWT | Dashboard login (org RBAC: admin / developer / analyst / viewer) |
| `platform_admin` | Cross-tenant HQ (`TRUSTLAYER_PLATFORM_ADMINS`) |

Middleware chain (simplified): CORS → rate limit → API key or JWT → org scope → RBAC.

### Data stores

| Store | Role |
|---|---|
| **PostgreSQL** | Orgs, users, API keys, sessions, page views, events, policies, model registry, consent, retention, audit |
| **Redis** | Event streams for the worker, rate-limit / short-lived cache |
| **ClickHouse** | Decision / event analytics for the console |

Migrations live under `migrations/` (`001` and `003`–`009` Postgres; `002` is ClickHouse init via compose). Browser page views are stored separately from evaluated trust sessions and report only a site-relative path and referrer origin.

### Calibration & policy coupling

A single embedded contract drives demo + API + policy:

- `internal/calibration/thresholds.json` — allow / verify / block cuts  
- `internal/calibration/tabular_weights.json` — logistic coefficients for bot / fraud / anomaly  
- `GET /v1/models/thresholds` — same table + field provenance for reviewers  

Policy rules (e.g. `deepfake_risk >= deepfake_block`, `human_probability < human_verify_below`) read these values at runtime — not hard-coded magic numbers in handlers.

### Shadow & rollback (model ops)

- Registry rows in `model_registry` (`internal/models`)  
- **Shadow:** score is computed and logged on evaluate (`shadow_scores`); production version still decides  
- **Rollback:** `POST /v1/models/:name/versions/:version/rollback` promotes a calibrated version without redeploying code  
- Production status requires `calibration_note` + `n_samples ≥ min_samples_for_production`

---

## Trust modules

Shields live under `internal/modules/` and are orchestrated by `internal/engine/modules/runner.go`.

| Module | Package | What it scores | Implementation |
|---|---|---|---|
| **Bot** | `modules/bot` | Automation / empty / robotic behavior | Calibrated tabular logistic when weights present; else heuristic |
| **Fraud** | `modules/fraud` | Device change, credential stuffing, network risk | Calibrated tabular; else heuristic |
| **Anomaly** | `modules/anomaly` | Session deviations (e.g. window-switch bursts) | Calibrated tabular; else heuristic |
| **Deepfake** | `modules/deepfake` | Face / liveness / voice-clone risk | ML service ONNX; event heuristic fallback |
| **Interview** | `modules/interview` | Integrity, AI-assist, window switching | Rule / event heuristics |
| **Spam** | `modules/spam` | Spammy interaction patterns | Heuristic |
| **Agent** | `modules/agent` | Agent behavior / authz risk | Heuristic |
| **Marketplace** | `modules/marketplace` | Buyer / seller risk, fraud signals, seller review integrity, and an opt-in recommendation | Heuristic module; included in evaluation and can escalate its recommendation to monitor / review / block |

### Engine packages

| Package | Path | Role |
|---|---|---|
| Evaluate | `internal/engine/evaluate` | One-shot orchestration |
| Policy | `internal/engine/policy` | Org policies + threshold cuts → action |
| Trust | `internal/engine/trust` | Weighted trust score |
| Risk | `internal/engine/risk` | Weighted risk score |
| Features | `internal/features` | Tabular feature vectors for calibrated heads |
| Uniqueness | `internal/uniqueness` | Optional org-scoped soft uniqueness |
| ML client | `internal/mlclient` | HTTP to FastAPI with circuit breaker |

### Field provenance (API honesty)

Every evaluate response can include `field_provenance` so reviewers do not need to read source:

| Field | Source |
|---|---|
| `human_probability` | **blend** (bot inverse · interview · 1−deepfake) — not a personhood model |
| `deepfake_risk` | **onnx** |
| `integrity_score` | **rule** |
| `recommendation` | **rule** (policy) |
| `modules.bot` / `fraud` / `anomaly` | **calibrated_tabular** (or heuristic fallback) |
| `trust_score` / `risk_score` | **rule** |

The Go modules are the canonical bot, fraud, and anomaly scorers. Legacy
Python heuristic routes (`/ml/bot`, `/ml/fraud`, `/ml/anomaly`, and
`/ml/evaluate`) are disabled unless `TRUSTLAYER_ENABLE_LEGACY_HEURISTICS=true`
is explicitly set; do not use them for production decisions.

### Marketplace evaluations

Request the opt-in `marketplace` module in session creation or `POST /v1/evaluate`. Set session metadata `marketplace_role` to `buyer` or `seller`; if omitted it defaults to `buyer`, while an invalid value produces a `review` recommendation. The response includes `modules.marketplace` with its role, heuristic implementation label, trust score, risk factors, fraud probability, and recommendation. Marketplace `monitor`, `review`, and `block` outcomes can escalate the top-level recommendation but never weaken a stricter policy decision. These are rule-based signals, not a trained fraud model.

---

## Repository layout

```
TrustLayerOS/
├── cmd/
│   ├── api/                 # HTTP API process
│   └── worker/              # Redis stream consumer + retention
├── internal/
│   ├── api/                 # Gin router, handlers, middleware
│   ├── auth/                # API keys, JWT, RBAC, demo seed (dev only)
│   ├── calibration/         # Embedded thresholds + tabular weights
│   ├── compliance/          # Consent, DSAR, retention policy
│   ├── config/              # Env loading; production fail-closed
│   ├── domain/              # Shared types (EvaluationResult, events, …)
│   ├── engine/              # evaluate · policy · trust · risk · modules runner
│   ├── features/            # Feature vectors for tabular models
│   ├── models/              # Model registry (shadow / rollback)
│   ├── modules/             # bot · fraud · anomaly · deepfake · interview · …
│   ├── mlclient/            # ML HTTP client + breaker
│   ├── session/ · events/ · reputation/ · uniqueness/ · webhook/ · …
├── ml/                      # FastAPI ONNX service + /demo + eval suite
│   ├── eval/                # Fixtures, train_tabular, run_eval, drift
│   └── models/              # Downloaded ONNX weights (gitignored)
├── dashboard/               # Next.js 16 operator console
├── migrations/              # Postgres (+ ClickHouse via compose)
├── docs/ops/                # secrets, deploy, backup, SLO, incident
├── scripts/loadtest/        # RPS / burst load tool
├── docker-compose.yml
├── Dockerfile               # multi-target: api | worker
└── .env.example
```

---

## Quick start

### Prerequisites

- Docker + Docker Compose **or** Go 1.27+, Python 3.11+, Node 24+, Postgres 16, Redis 7
- ~700 MB disk for ONNX weights (`ml/download_models.py`) if you need media inference  

### Full stack (recommended)

```bash
cp .env.example .env
docker compose up --build
```

| Service | URL |
|---|---|
| API health | http://127.0.0.1:8080/health |
| API ready | http://127.0.0.1:8080/ready |
| ML demo (dev) | http://127.0.0.1:8001/demo |
| Dashboard | http://127.0.0.1:3000 |
| Mailpit | http://127.0.0.1:8025 |

**Development demo credentials** (seeded only when demo surfaces are enabled — never in production):

| | |
|---|---|
| Console | `demo@trustlayer.local` / `trustlayer-demo` |
| Public API key | `tl_public_demodemo12DEADBEEF00000001` |
| Org | `DEMO_ORG_ID=org_dev` |

### Laptop media demo only

```powershell
powershell -ExecutionPolicy Bypass -File ml\run_demo.ps1
```

### Local processes (without full compose)

```bash
docker compose up postgres redis clickhouse -d
cp .env.example .env
# Apply PostgreSQL migrations in numeric order (002 is ClickHouse-only).
for migration in migrations/{001,003,004,005,006,007,008,009,010}_*.sql; do
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$migration"
done
go run ./cmd/api
go run ./cmd/worker
cd ml && python -m uvicorn main:app --host 127.0.0.1 --port 8001
cd dashboard && npm ci && npm run dev
```

Compose runs these SQL files automatically only when PostgreSQL initializes a
new data volume. For an existing volume, apply each newly added migration
explicitly after recreating the PostgreSQL container so the migration files
are mounted.

### Smoke evaluate

```bash
curl -s http://127.0.0.1:8080/v1/sessions \
  -H "Authorization: Bearer tl_public_demodemo12DEADBEEF00000001" \
  -H "Content-Type: application/json" \
  -d '{"type":"interview"}'
# then POST /v1/events and POST /v1/evaluate with the session_id
```

Prefer the [TrustLayer SDK](https://github.com/trustlayer/TrustLayerSDK) `verifyHuman()` for end-to-end capture + evaluate.

---

## HTTP API

Base path: `/v1`. Probes (no auth): `GET /health`, `GET /ready`, `GET /status`.

| Area | Methods |
|---|---|
| **Account** | `POST /account/signup`, `/login`; `GET /account/me`; invites |
| **Org / RBAC** | `GET /org`, members, invites |
| **Keys** | `GET\|POST /auth/keys`, `DELETE /auth/keys/:id`, `/keys/rotate`, `/token` (secret key) |
| **Projects** | `GET\|POST /projects`, `GET\|PUT\|DELETE /projects/:id`, `POST /projects/:id/restore` (JWT; delete archives and revokes keys) |
| **Page views** | `POST /pageviews` (project public key); `GET /analytics/pageviews` (dashboard JWT) |
| **Sessions** | `GET\|POST /sessions`, `GET /sessions/:id`, `POST …/complete`, `POST …/liveness/challenge`, `GET …/stream` (SSE) |
| **Events** | `POST /events`, `POST /events/batch` |
| **Trust** | `GET /trust/:session_id`, `GET /risk/:session_id`, **`POST /evaluate`** |
| **Webhooks** | Register, list, delete, and inspect persisted delivery status / attempts (secret key) |
| **Policies** | CRUD (secret key) |
| **Alerts** | list + resolve |
| **Analytics** | `GET /analytics/overview`, `/analytics/pageviews` |
| **Models** | `GET /models`, `/models/metrics/summary`, `/models/thresholds`; shadow & rollback |
| **Compliance** | consent, export, delete, retention, audit |
| **Platform HQ** | `/platform/*` (platform admin) |

For the current response shape, recommendation values, provenance, and missing-signal limitations, see the [evaluation contract](docs/evaluation-contract.md).

---

## Evaluation contract

| Output | Meaning |
|---|---|
| `human_probability`, `deepfake_risk`, `integrity_score` | Numeric outputs; see the contract for interpretation and evidence limitations |
| `recommendation` | `allow` \| `monitor` \| `verify` \| `review` \| `restrict` \| `block` |
| `trust_score`, `risk_score` | Detailed score objects and reasons |
| `modules.*` | Optional per-module detail blocks, including `marketplace` |
| `field_provenance` | Optional source label and note per evaluated field; not a signal-coverage indicator |
| `shadow_scores` | Optional diagnostic outputs; never drive the recommendation |

Threshold table: `internal/calibration/thresholds.json` and `GET /v1/models/thresholds`. Scores and confidence are not universal or calibrated probabilities; validate them for the intended use before applying consequential policy.

---

## Configuration

Copy `.env.example` → `.env`. Critical variables:

| Variable | Notes |
|---|---|
| `ENVIRONMENT` | `development` \| `staging` \| `production` |
| `DATABASE_URL` / `REDIS_URL` / `CLICKHOUSE_URL` | Infra |
| `JWT_SECRET`, `API_KEY_SECRET`, `WEBHOOK_SECRET`, `ENCRYPTION_KEY` | ≥32 chars; production refuses `changeme*` / empty |
| `CORS_ORIGINS` | Explicit allowlist; **required in production** (no `*`) |
| `ML_SERVICE_URL` | Default `http://localhost:8001` |
| `TRUSTLAYER_ML_TOKEN` | Shared API ↔ ML header secret |
| `TRUSTLAYER_ENABLE_DEMO` | Forced off in production |
| `TRUSTLAYER_PLATFORM_ADMINS` | HQ operator emails |
| `RATE_LIMIT_*`, `SESSION_TTL_HOURS` | Tuning |

Production boot is **fail-closed** on weak secrets, open CORS, and demo surfaces. See `docs/ops/secrets.md` and `docs/ops/deploy.md`.

---

## Dashboard

Next.js 16 app in `dashboard/` (port **3000**). Runtime versions and tested CI ranges are listed in [runtime support policy](docs/ops/runtime-support.md).

| Surface | Purpose |
|---|---|
| Marketing | Positioning and product information |
| Auth | Signup / login / invite accept |
| Tenant console | Sessions, analytics, alerts, policies, webhooks, **Models**, compliance, team |
| Platform HQ | Cross-tenant ops (platform admin only) |

The tenant console defaults to **All projects**. Its activity-scope selector persists per organization and filters the dashboard, sessions, alerts, signals, analytics, and HTTP request logs. Project pages bring together project-specific keys, sessions, analytics, request logs, and a server-side SDK quick start. Policies, webhooks, and organization administration remain organization-wide.

Operational logs are attributed to a project when the request uses a project key or a validated project filter. Older logs without project attribution remain visible under **All projects**.

Models page shows calibration badges, threshold table, and shadow / rollback actions. No model can appear as **production** without a calibration note and minimum sample count.

---

## ML service

| | |
|---|---|
| Entry | `ml/main.py` (FastAPI / Uvicorn) |
| Port | `8001` |
| Media models | Deepfake ViT, MiniFASNet liveness, Wav2Vec2 voice, YuNet face |
| Download | `python ml/download_models.py` → `ml/models/` (~700 MB, gitignored). Exits non-zero if `voice_wav2vec2.onnx` is missing. |
| Routes | `/health`, `/ready`, `/ml/deepfake`, `/ml/liveness`, `/ml/voice`, `/ml/analyze`, … |
| Demo | `GET /demo` — **disabled in production** |

The Go API calls ML through `internal/mlclient` (timeouts + circuit breaker). If ML is down, deepfake falls back to event heuristics; readiness probes reflect dependency health.

### Offline eval suite

```bash
cd ml/eval
python generate_fixtures.py   # optional regenerate
python train_tabular.py       # writes internal/calibration/tabular_weights.json
python run_eval.py --ci       # hold-out metrics + FNR/FPR budgets
python check_drift.py         # F1 drift vs baseline
```

Fixtures are synthetic (≥50 per class). Replace with private real clips under `ml/data/` before claiming a production ROC.

---

## Model ops & calibration

| Concern | Mechanism |
|---|---|
| Threshold contract | Embedded JSON + policy engine |
| Tabular bot/fraud/anomaly | Logistic weights from `train_tabular.py` |
| Media heads | OSS ONNX — labeled `onnx-uncalibrated` in registry |
| CI gate | `run_eval.py --ci` + `check_drift.py` in GitHub Actions |
| Shadow | Scores logged; production decides |
| Rollback | Registry API / Models console |

---

## Security & privacy

- **Secrets:** production rejects missing, placeholder, or short secrets; operators must supply high-entropy values
- **Demo surfaces:** `/demo`, seeded demo user/keys only when demo mode is enabled (never production)
- **CORS:** allowlist only in production
- **Consent:** biometric paths check stored grants for user-linked events; subjectless scene flows use event-level consent flags
- **Retention:** per-org policy enforced by worker; raw image/audio/PCM fields are stripped by default after scoring
- **Feature vectors:** field-encrypted; biometric ingestion fails closed if encryption is unavailable or fails
- **Raw-media opt-in:** enabling retention stores raw media in event payloads without application-level field encryption; validate storage encryption and access controls first
- **DSAR:** export + delete for a subject ID
- **Soft uniqueness:** org-scoped repeat-attacker signal — **not** global personhood
- **Security/data flow:** [code-level inventory](docs/security/data-flow.md); it is not a completed threat-model review or certification

Encryption-key derivation is not KMS-backed or safely rotatable yet. The inventory explains the compatibility risk before changing the current ciphertext format.

Default product line: **session features and scores by default; raw media is disabled unless an organization explicitly opts in and configures appropriate storage controls.**

---

## Operations

| Doc | Topic |
|---|---|
| `docs/ops/deploy.md` | TLS termination, compose → cloud |
| `docs/ops/cloudflare-tunnel.md` | Windows-hosted Cloudflare Tunnel routes and production checks |
| `docs/ops/secrets.md` | Rotation |
| `docs/ops/backup-restore.md` | Postgres drill |
| `docs/ops/slo.md` | Latency / uptime targets |
| `docs/ops/incident-runbook.md` | Disable a model, page path |
| `docs/ops/status.md` | Status page notes |

Load test:

```bash
go run ./scripts/loadtest -base http://127.0.0.1:8080 -key "$TRUSTLAYER_LOADTEST_KEY" -rps 50 -dur 30s -burst 200
```

---

## Testing & CI

```bash
go test ./...
cd ml && python -m pytest tests/test_evaluate_contract.py -q
cd ml/eval && python run_eval.py --ci && python check_drift.py
```

GitHub Actions (`.github/workflows/ci.yml`): Go tests + `govulncheck`, ML contract + eval budgets, dashboard `npm ci` / audit, Docker image builds for api / worker / ml.

---

## Honesty & maturity

| Area | Status |
|---|---|
| Session + event + evaluate path | **Built** |
| Policy + calibration contract | **Built** |
| Bot / fraud / anomaly tabular v0 | **Built** on synthetic labeled fixtures — retrain on real partner data before “production ML” marketing |
| Deepfake / liveness / voice | **OSS ONNX** — thresholds calibrated; weights are not a proprietary trained CNN |
| Interview integrity | **Rule heuristics** |
| Spam / agent | **Heuristic** |
| Marketplace module | **Built** — included in the evaluation runner; heuristic, not a trained fraud model |
| Soft uniqueness | **Org-scoped optional** — not Worldcoin-style personhood |
| Public / paid release | See TrustLayerDocs `10-Roadmap/public_release.md` |

**Claim:** continuous multi-signal session authenticity API.  
**Do not claim:** unique personhood, KYC replacement, CAPTCHA replacement, or bank-scale fraud until real labeled data and measured hosted SLOs say so.

Hosted billing, plan entitlements, usage quotas, and overage enforcement are
not implemented in these repositories. A hosted commercial deployment needs
an external owner for those controls before enabling paid self-serve plans.

---

## Related repositories

| Repo | Role |
|---|---|
| **TrustLayerSDK** | TypeScript / Python / React clients — `verifyHuman()`, collectors, middleware |
| **TrustLayerDocs** | Product architecture, API docs, roadmap, public release checklist |

---

## License

MIT — see `LICENSE`.
