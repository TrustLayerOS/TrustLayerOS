# SLOs & latency budgets

Measure before promising. Numbers below are **pilot targets**, not contractual SLAs until H3 load reports exist.

## Availability

| Service | Target | Probe |
|---|---|---|
| API | 99.5% monthly (paid pilots) | `/ready` success from synthetic check |
| ML | best-effort; API degrades via circuit breaker | `/ready` on ML |

Status JSON: `GET /status` on the API.

## Latency budgets (p95)

| Path | Budget |
|---|---|
| `POST /v1/events` (no media scoring) | ≤ 200 ms |
| `POST /v1/evaluate` (no remote ML) | ≤ 500 ms |
| `POST /v1/evaluate` / events with media ONNX | ≤ 5 s |
| `GET /v1/sessions` | ≤ 500 ms |

## Load harness

```bash
# Sustained 50 RPS for 30s, then optional burst 200 RPS for 5s
go run ./scripts/loadtest \
  -base http://127.0.0.1:8080 \
  -key "$TRUSTLAYER_LOADTEST_KEY" \
  -rps 50 -dur 30s -burst 200
```

Check the report into a private ops folder or paste summary under CI artifacts. Fail the run if list/sessions p95 &gt; 500 ms on a warm local/staging box.

## Error budget

At 99.5% monthly ≈ 3.6 hours downtime. Prefer disabling a bad model (circuit open / registry flag) over hard-downing the API.
