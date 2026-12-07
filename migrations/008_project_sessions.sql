ALTER TABLE sessions
    ADD COLUMN IF NOT EXISTS project_id VARCHAR(64)
        REFERENCES projects(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_sessions_project_created
    ON sessions(project_id, created_at DESC);
