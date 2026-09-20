# Backup & restore drill

## What to back up

| Store | Contents | RPO target (pilots) |
|---|---|---|
| Postgres | orgs, sessions, events, keys, audit, consent | ≤ 24h (prefer continuous WAL) |
| Redis | rate limits, replay nonces, challenges | ephemeral — OK to lose |
| ClickHouse | analytics (not decision path) | ≤ 7d |
| Object / model volume | ONNX weights | rebuild from `download_models.py` |

## Postgres backup (compose / local)

```bash
docker compose exec -T postgres pg_dump -U postgres trustlayer | gzip > backup-$(date +%Y%m%d).sql.gz
```

## Restore drill (quarterly)

1. Spin a throwaway Postgres (`docker run -e POSTGRES_PASSWORD=… postgres:16`).
2. `gunzip -c backup-YYYYMMDD.sql.gz | psql …`
3. Point a staging API at it with production-strength secrets.
4. `curl -sf localhost:8080/ready` and log in to the dashboard; open one session.
5. Record time-to-restore in this file’s ops log (private).

## ClickHouse (optional)

```bash
clickhouse-client --query "BACKUP DATABASE trustlayer_analytics TO Disk('backups', 'ch-YYYYMMDD.zip')"
```

If evaluate does not read ClickHouse, CH restore is analytics-only.

## Pass criteria

- Restore completes in &lt; 2 hours for pilot-sized DB.
- `/ready` green; one known session ID still loads.
- Document who ran the drill and the date.
