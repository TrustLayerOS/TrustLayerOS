-- Operational request log. Route, status, and a short reason only.
-- No bodies, raw media, or secrets.

CREATE TABLE IF NOT EXISTS operational_logs (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    method          VARCHAR(16)  NOT NULL,
    route           VARCHAR(180) NOT NULL,
    status          INT          NOT NULL,
    reason          VARCHAR(80)  NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_oplog_org_created
    ON operational_logs (organization_id, created_at DESC);
