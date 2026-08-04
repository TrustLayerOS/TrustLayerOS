-- TrustLayerOS Users, Org Membership & Invitations
-- Migration: 004_users_orgs_rbac

-- ─── Users ────────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS users (
    id              VARCHAR(64)  PRIMARY KEY,
    email           VARCHAR(320) NOT NULL,
    password_hash   TEXT         NOT NULL,
    name            VARCHAR(255) NOT NULL,
    email_verified  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    last_login_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_lower ON users (LOWER(email));

-- ─── Organization Members (RBAC) ──────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS org_members (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         VARCHAR(64)  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(32)  NOT NULL CHECK (role IN ('admin', 'developer', 'analyst', 'viewer')),
    invited_by      VARCHAR(64)  REFERENCES users(id) ON DELETE SET NULL,
    joined_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_org_members_org  ON org_members(organization_id);
CREATE INDEX IF NOT EXISTS idx_org_members_user ON org_members(user_id);

-- ─── Invitations ──────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS invitations (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email           VARCHAR(320) NOT NULL,
    role            VARCHAR(32)  NOT NULL CHECK (role IN ('admin', 'developer', 'analyst', 'viewer')),
    token           VARCHAR(128) NOT NULL UNIQUE,
    invited_by      VARCHAR(64)  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status          VARCHAR(32)  NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'accepted', 'revoked', 'expired')),
    expires_at      TIMESTAMPTZ  NOT NULL,
    accepted_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invitations_org    ON invitations(organization_id);
CREATE INDEX IF NOT EXISTS idx_invitations_token  ON invitations(token);
CREATE INDEX IF NOT EXISTS idx_invitations_email  ON invitations(LOWER(email));
CREATE INDEX IF NOT EXISTS idx_invitations_status ON invitations(status) WHERE status = 'pending';
