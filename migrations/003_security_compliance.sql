-- TrustLayerOS Security & Compliance Schema
-- Migration: 003_security_compliance

-- ─── Audit Logs ───────────────────────────────────────────────────────────────
-- Full audit trail of every sensitive action in the system.

CREATE TABLE IF NOT EXISTS audit_logs (
    id              VARCHAR(64)  PRIMARY KEY DEFAULT ('audit_' || gen_random_uuid()),
    organization_id VARCHAR(64)  REFERENCES organizations(id) ON DELETE SET NULL,
    actor_id        VARCHAR(255) NOT NULL,  -- user_id or api_key_id
    actor_type      VARCHAR(32)  NOT NULL,  -- user | api_key | system
    action          VARCHAR(128) NOT NULL,  -- e.g. session.created, policy.updated
    resource_type   VARCHAR(64),            -- session | event | policy | webhook | api_key
    resource_id     VARCHAR(64),
    ip_address      VARCHAR(64),
    user_agent      TEXT,
    metadata        JSONB        NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_org        ON audit_logs(organization_id);
CREATE INDEX IF NOT EXISTS idx_audit_actor      ON audit_logs(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_action     ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON audit_logs(created_at);

-- ─── Consent Records ──────────────────────────────────────────────────────────
-- Track user consent for signal collection.

CREATE TABLE IF NOT EXISTS consent_records (
    id              VARCHAR(64)  PRIMARY KEY DEFAULT ('con_' || gen_random_uuid()),
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         VARCHAR(255) NOT NULL,
    consent_type    VARCHAR(64)  NOT NULL,   -- signal_collection | data_processing | analytics
    granted         BOOLEAN      NOT NULL DEFAULT FALSE,
    version         VARCHAR(32)  NOT NULL DEFAULT '1.0',
    ip_address      VARCHAR(64),
    user_agent      TEXT,
    granted_at      TIMESTAMPTZ,
    revoked_at      TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_consent_org_user ON consent_records(organization_id, user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_consent_unique ON consent_records(organization_id, user_id, consent_type)
    WHERE revoked_at IS NULL;

-- ─── Data Retention Policies ──────────────────────────────────────────────────
-- Per-org configurable retention.

CREATE TABLE IF NOT EXISTS retention_policies (
    id                  VARCHAR(64)  PRIMARY KEY DEFAULT ('ret_' || gen_random_uuid()),
    organization_id     VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE UNIQUE,
    session_retention_days  INT      NOT NULL DEFAULT 90,
    event_retention_days    INT      NOT NULL DEFAULT 90,
    audit_retention_days    INT      NOT NULL DEFAULT 365,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ─── Event Deduplication / Replay Protection ──────────────────────────────────
-- Stores event nonces to prevent replay attacks.

CREATE TABLE IF NOT EXISTS event_nonces (
    nonce       VARCHAR(128) PRIMARY KEY,
    org_id      VARCHAR(64)  NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Nonces expire after 5 minutes; clean up automatically via TTL in application.
CREATE INDEX IF NOT EXISTS idx_nonces_created ON event_nonces(created_at);

-- ─── Alerts ───────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS alerts (
    id              VARCHAR(64)  PRIMARY KEY DEFAULT ('alert_' || gen_random_uuid()),
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    session_id      VARCHAR(64)  REFERENCES sessions(id) ON DELETE SET NULL,
    user_id         VARCHAR(255),
    severity        VARCHAR(16)  NOT NULL,  -- critical | high | medium | low
    type            VARCHAR(64)  NOT NULL,  -- risk | identity | behavior | system
    title           VARCHAR(255) NOT NULL,
    description     TEXT,
    risk_score      NUMERIC(5,2),
    signals         JSONB        NOT NULL DEFAULT '[]',
    status          VARCHAR(32)  NOT NULL DEFAULT 'open',  -- open | investigating | resolved
    resolved_by     VARCHAR(255),
    resolved_at     TIMESTAMPTZ,
    notes           TEXT,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_alerts_org      ON alerts(organization_id);
CREATE INDEX IF NOT EXISTS idx_alerts_status   ON alerts(status);
CREATE INDEX IF NOT EXISTS idx_alerts_severity ON alerts(severity);
CREATE INDEX IF NOT EXISTS idx_alerts_created  ON alerts(created_at);

-- ─── Alert Rules ──────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS alert_rules (
    id              VARCHAR(64)  PRIMARY KEY DEFAULT ('rule_' || gen_random_uuid()),
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    condition_field VARCHAR(64)  NOT NULL,   -- risk_score | trust_score | module.*
    condition_op    VARCHAR(8)   NOT NULL,   -- gt | gte | lt | lte
    threshold       NUMERIC(5,2) NOT NULL,
    severity        VARCHAR(16)  NOT NULL DEFAULT 'high',
    channels        JSONB        NOT NULL DEFAULT '["dashboard"]',  -- dashboard | email | slack | webhook
    enabled         BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ─── Model Registry ───────────────────────────────────────────────────────────
-- Track ML model versions for governance and canary deployments.

CREATE TABLE IF NOT EXISTS model_registry (
    id              VARCHAR(64)  PRIMARY KEY DEFAULT ('model_' || gen_random_uuid()),
    name            VARCHAR(128) NOT NULL,   -- fraud_detector | bot_detector | deepfake_detector
    version         VARCHAR(32)  NOT NULL,   -- v1.0.0
    status          VARCHAR(32)  NOT NULL DEFAULT 'staging', -- staging | canary | production | retired
    traffic_weight  NUMERIC(5,2) NOT NULL DEFAULT 0,  -- 0–100 % of traffic
    precision_score NUMERIC(5,4),
    recall_score    NUMERIC(5,4),
    f1_score        NUMERIC(5,4),
    auc_roc         NUMERIC(5,4),
    false_pos_rate  NUMERIC(5,4),
    artifact_path   TEXT,
    parameters      JSONB        NOT NULL DEFAULT '{}',
    deployed_by     VARCHAR(255),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deployed_at     TIMESTAMPTZ,
    UNIQUE(name, version)
);

-- ─── Webhook Delivery History ─────────────────────────────────────────────────
-- Already have webhook_deliveries — add index for the new endpoint.

CREATE INDEX IF NOT EXISTS idx_whdel_created ON webhook_deliveries(created_at);

-- ─── Default retention policy for dev org ─────────────────────────────────────

INSERT INTO retention_policies (organization_id, session_retention_days, event_retention_days, audit_retention_days)
VALUES ('org_dev', 90, 90, 365)
ON CONFLICT DO NOTHING;

-- ─── Default alert rules for dev org ──────────────────────────────────────────

INSERT INTO alert_rules (organization_id, name, condition_field, condition_op, threshold, severity)
VALUES
    ('org_dev', 'Critical Risk', 'risk_score', 'gte', 90, 'critical'),
    ('org_dev', 'High Risk',     'risk_score', 'gte', 70, 'high'),
    ('org_dev', 'Low Trust',     'trust_score', 'lte', 40, 'high')
ON CONFLICT DO NOTHING;
