ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS page_views (
    id              VARCHAR(64) PRIMARY KEY,
    organization_id VARCHAR(64) NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id      VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    path            VARCHAR(512) NOT NULL,
    referrer_origin VARCHAR(512) NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_page_views_project_created
    ON page_views(project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_page_views_org_created
    ON page_views(organization_id, created_at DESC);
