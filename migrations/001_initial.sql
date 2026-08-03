-- TrustLayerOS Initial Schema
-- Migration: 001_initial

-- ─── Extensions ──────────────────────────────────────────────────────────────

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ─── Organizations ────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS organizations (
    id          VARCHAR(64)  PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    plan        VARCHAR(32)  NOT NULL DEFAULT 'free',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ─── Projects ─────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS projects (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projects_org ON projects(organization_id);

-- ─── API Keys ─────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS api_keys (
    id              VARCHAR(64)  PRIMARY KEY DEFAULT ('key_' || gen_random_uuid()),
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id      VARCHAR(64)  REFERENCES projects(id) ON DELETE SET NULL,
    name            VARCHAR(255) NOT NULL,
    key_hash        TEXT         NOT NULL,
    key_prefix      VARCHAR(32)  NOT NULL,
    key_type        VARCHAR(16)  NOT NULL CHECK (key_type IN ('public', 'secret')),
    last_used_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    revoked_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_api_keys_prefix_type ON api_keys(key_prefix, key_type);
CREATE INDEX IF NOT EXISTS idx_api_keys_org         ON api_keys(organization_id);

-- ─── Sessions ─────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS sessions (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         VARCHAR(255),
    type            VARCHAR(32)  NOT NULL,
    status          VARCHAR(32)  NOT NULL DEFAULT 'created',
    modules         TEXT[]       NOT NULL DEFAULT '{}',
    risk_threshold  INT          NOT NULL DEFAULT 70,
    trust_score     NUMERIC(5,2),
    risk_score      NUMERIC(5,2),
    metadata        JSONB        NOT NULL DEFAULT '{}',
    expires_at      TIMESTAMPTZ  NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_sessions_org        ON sessions(organization_id);
CREATE INDEX IF NOT EXISTS idx_sessions_user       ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_status     ON sessions(status);
CREATE INDEX IF NOT EXISTS idx_sessions_created_at ON sessions(created_at);

-- ─── Events ───────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS events (
    id          VARCHAR(64)  PRIMARY KEY,
    session_id  VARCHAR(64)  NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    org_id      VARCHAR(64)  NOT NULL,
    type        VARCHAR(64)  NOT NULL,
    data        JSONB        NOT NULL DEFAULT '{}',
    processed   BOOLEAN      NOT NULL DEFAULT FALSE,
    timestamp   TIMESTAMPTZ  NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_events_session    ON events(session_id);
CREATE INDEX IF NOT EXISTS idx_events_type       ON events(type);
CREATE INDEX IF NOT EXISTS idx_events_timestamp  ON events(timestamp);
CREATE INDEX IF NOT EXISTS idx_events_processed  ON events(processed) WHERE processed = FALSE;

-- ─── Reputation ───────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS reputation (
    id          VARCHAR(64)  PRIMARY KEY,
    entity_type VARCHAR(32)  NOT NULL,
    entity_id   VARCHAR(255) NOT NULL,
    score       NUMERIC(5,2) NOT NULL DEFAULT 50.0,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE(entity_type, entity_id)
);

CREATE INDEX IF NOT EXISTS idx_reputation_entity ON reputation(entity_type, entity_id);

CREATE TABLE IF NOT EXISTS reputation_events (
    id          VARCHAR(64)  PRIMARY KEY,
    entity_type VARCHAR(32)  NOT NULL,
    entity_id   VARCHAR(255) NOT NULL,
    delta       NUMERIC(5,2) NOT NULL,
    reason      TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_repevt_entity ON reputation_events(entity_type, entity_id);

-- ─── Policies ─────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS policies (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    conditions      JSONB        NOT NULL DEFAULT '[]',
    condition_logic VARCHAR(8)   NOT NULL DEFAULT 'AND',
    action          VARCHAR(32)  NOT NULL,
    priority        INT          NOT NULL DEFAULT 500,
    enabled         BOOLEAN      NOT NULL DEFAULT TRUE,
    version         INT          NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_policies_org     ON policies(organization_id);
CREATE INDEX IF NOT EXISTS idx_policies_enabled ON policies(enabled);

-- ─── Webhooks ─────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS webhooks (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    url             TEXT         NOT NULL,
    events          JSONB        NOT NULL DEFAULT '[]',
    secret          TEXT         NOT NULL,
    active          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_webhooks_org ON webhooks(organization_id);

CREATE TABLE IF NOT EXISTS webhook_deliveries (
    id           VARCHAR(64)  PRIMARY KEY,
    webhook_id   VARCHAR(64)  NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    event_type   VARCHAR(64)  NOT NULL,
    payload      JSONB        NOT NULL DEFAULT '{}',
    status       VARCHAR(32)  NOT NULL DEFAULT 'pending',
    attempts     INT          NOT NULL DEFAULT 0,
    last_attempt TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_whdel_webhook ON webhook_deliveries(webhook_id);
CREATE INDEX IF NOT EXISTS idx_whdel_status  ON webhook_deliveries(status);

-- ─── Trust History ────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS trust_history (
    id          VARCHAR(64)  PRIMARY KEY DEFAULT ('th_' || gen_random_uuid()),
    session_id  VARCHAR(64)  NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    trust_score NUMERIC(5,2) NOT NULL,
    risk_score  NUMERIC(5,2) NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_thistory_session    ON trust_history(session_id);
CREATE INDEX IF NOT EXISTS idx_thistory_created_at ON trust_history(created_at);

-- ─── Seed: Default organization for development ───────────────────────────────

INSERT INTO organizations (id, name, plan, created_at, updated_at)
VALUES ('org_dev', 'Development Org', 'enterprise', NOW(), NOW())
ON CONFLICT DO NOTHING;
