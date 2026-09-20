# Status page

Public operator snapshot (no auth):

```
GET https://api.yourdomain.com/status
```

Example:

```json
{
  "status": "operational",
  "components": {
    "api": "operational",
    "postgres": "operational",
    "redis": "operational",
    "ml": "configured"
  },
  "slo": {
    "target_uptime": "99.5%",
    "p95_events_ingest_ms": 200,
    "p95_evaluate_no_media_ms": 500,
    "p95_evaluate_media_ms": 5000
  }
}
```

Wire this JSON into a simple static page or Statuspage.io component check. Do not put secrets or org data on the status page.

Synthetic check (every 1 min):

```bash
curl -sf https://api.yourdomain.com/ready >/dev/null
```
