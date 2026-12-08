# TrustLayerOS end-to-end demo checks

Exercises the same paths the SDK and dashboard Scenes use against a running compose stack.

## Prerequisites

```bash
docker compose up --build -d
# wait until api, ml, dashboard are healthy
```

Compose applies the initialization migrations to a new PostgreSQL volume. If
the volume already exists, apply any missing migrations before running the
tests.

## Run

```bash
# PowerShell
$env:TRUSTLAYER_E2E='1'; go test ./scripts/e2e/ -count=1 -timeout 5m -v
```

Optional overrides: `TRUSTLAYER_API_URL`, `TRUSTLAYER_ML_URL`, `TRUSTLAYER_PUBLIC_KEY`.

## Coverage

| Test | What it proves |
|---|---|
| Probes | `/health` + `/ready` on API and ML |
| Demo login | `demo@trustlayer.local` + Signals list |
| Bot | WebDriver / robotic mouse → events logged → evaluate |
| Agent | Agent + permission break → `is_authorized: false` |
| Voice | `voice_liveness` PCM → deepfake path |
| Image | `face_frame` → deepfake path |
| SDK batch | Batch events + evaluate contract |
| Project-scoped SDK flow | Signup → create project + key → create session → batch events → evaluate → verify logs contain only that project |
| Dossiers Onboard | IDV-passed metadata → face + liveness + voice → **complete** → risk bucket; fails if `implementation=heuristic_fallback` |
| HTTP logs | Operational request log |

Cross-repo SDK live tests: in TrustLayerSDK set `TRUSTLAYER_E2E=1` and run `npm test -- tests/e2e.live.test.ts`.
