# Deploy with TLS

TrustLayerOS terminates HTTP inside the container. Put TLS at the edge.

## Recommended layout

```
Internet → CDN / LB (TLS 1.2+) → API :8080
                               → Dashboard :3000
                     (private) → ML :8001   # not public
                     (private) → Postgres / Redis / ClickHouse
```

## Fly.io (example)

```toml
# fly.toml (api)
[http_service]
  internal_port = 8080
  force_https = true
```

Set secrets:

```bash
fly secrets set ENVIRONMENT=production \
  JWT_SECRET=... WEBHOOK_SECRET=... API_KEY_SECRET=... ENCRYPTION_KEY=... \
  CORS_ORIGINS=https://app.yourdomain.com \
  TRUSTLAYER_ML_TOKEN=... \
  DATABASE_URL=... REDIS_URL=... ML_SERVICE_URL=http://ml.internal:8001
```

## AWS / k8s

- ALB / Ingress with ACM certificate; backend protocol HTTP to pods.
- NetworkPolicy: only API pods can reach ML on 8001.
- Readiness probe: `GET /ready` (Postgres + Redis).
- Liveness probe: `GET /health`.

## Headers

At the proxy, set `X-Forwarded-Proto: https` and prefer HSTS on the public host.

## Do not

- Expose ML `:8001` or Postgres / Redis / ClickHouse publicly.
- Run with `ENVIRONMENT=development` in a shared cloud project.
- Enable `TRUSTLAYER_ENABLE_DEMO` in production (boot will fail anyway).
