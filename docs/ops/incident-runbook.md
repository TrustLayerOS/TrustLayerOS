# Incident runbook

## Severity

| Sev | Meaning | Example |
|---|---|---|
| SEV1 | Evaluate / ingest down for all orgs | `/ready` failing, DB down |
| SEV2 | Media path broken; API up | ML circuit open, ONNX OOM |
| SEV3 | Single-tenant or elevated errors | one org’s key revoked wrongly |

## Who pages

1. On-call engineer (rotate among founders until a formal roster exists).
2. If biometric data may have leaked → also compliance owner.

## First 15 minutes

1. Check `GET /status` and `GET /ready`.
2. Check API + ML + Postgres + Redis container/pod health.
3. If ML is timing out: confirm circuit breaker messages in API logs (`ml circuit open`). API should keep serving non-media evaluates.
4. If secrets leaked: rotate per `secrets.md`; revoke API keys via `POST /v1/auth/keys/rotate`.
5. Post a short note on the status page / Slack: impact, next update time.

## Disable a model

1. Dashboard **Models** → mark version inactive / roll back registry entry, **or**
2. Set `ML_SERVICE_URL=""` on API (disables remote ML; modules fall back to heuristics) and restart, **or**
3. Scale ML replicas to 0 and rely on circuit breaker (events still ingest; scores degrade honestly).

## Afterward

- Write a short postmortem (timeline, root cause, action items).
- If consent/deletion APIs were involved, verify `audit_logs` rows for `consent.*` / `user_data.deleted` / `api_key.*`.
