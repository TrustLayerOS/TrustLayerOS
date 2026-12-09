# Secret management & rotation

## Boot rules

| Environment | Behavior |
|---|---|
| `development` | Missing secrets fall back to `changeme-*` placeholders (local only) |
| `staging` / `production` | API **refuses to start** if `JWT_SECRET`, `WEBHOOK_SECRET`, `API_KEY_SECRET`, or `ENCRYPTION_KEY` are empty, &lt;32 chars, or look like `changeme` / `dev-` / `for-development` |
| `production` | API, worker, and ML must share the same strong `TRUSTLAYER_ML_TOKEN`; ML refuses `TRUSTLAYER_ENABLE_LEGACY_HEURISTICS=true`; API also requires `CORS_ORIGINS` (no `*`) and rejects `TRUSTLAYER_ENABLE_DEMO=true` |

Generate secrets:

```bash
openssl rand -hex 32
```

## Rotation procedure

1. Generate a new secret value; store it in your secret manager (Doppler / AWS SM / Vault).
2. **JWT_SECRET** — deploy new value; existing dashboard sessions invalidate (users re-login). Prefer short overlap only if you run dual-verify (not implemented; plan a maintenance window).
3. **API_KEY_SECRET** — used for key material derivation helpers; rotating does **not** revoke issued `tl_public_` / `tl_secret_` keys (those are bcrypt-hashed in Postgres). Rotate customer keys via `POST /v1/auth/keys/rotate`.
4. **WEBHOOK_SECRET** — update OS and every subscriber; deliveries fail until both sides match.
5. **ENCRYPTION_KEY** — rotating without re-encrypting existing blobs makes old biometric fields unreadable. Schedule a re-encrypt job before rotation, or treat as break-glass.
6. **TRUSTLAYER_ML_TOKEN** — set the same value on API, worker, and ML; rolling restart all three.

## Demo keys

Well-known demo keys (`tl_public_demodemo12…`) and `demo@trustlayer.local` are seeded only when `DemoSurfacesEnabled()` is true (development, or non-prod with `TRUSTLAYER_ENABLE_DEMO`). They never seed in production.

## Checklist before production cutover

- [ ] Four app secrets and the shared ML token are unique, high-entropy, and rotated from compose defaults; the ML token is set on API, worker, and ML
- [ ] `CORS_ORIGINS` lists only dashboard / SDK hosts
- [ ] `TRUSTLAYER_PLATFORM_ADMINS` set explicitly
- [ ] Demo user / demo keys absent (`SELECT * FROM api_keys WHERE name ILIKE '%demo%'`)
