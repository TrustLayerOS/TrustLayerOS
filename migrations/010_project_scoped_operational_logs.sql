ALTER TABLE operational_logs
    ADD COLUMN IF NOT EXISTS project_id VARCHAR(64)
        REFERENCES projects(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_oplog_org_project_created
    ON operational_logs (organization_id, project_id, created_at DESC);
