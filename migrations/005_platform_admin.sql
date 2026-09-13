-- Platform HQ: founder-level access across all tenants.
-- Org admin is still scoped to one organization.

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS platform_admin BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_users_platform_admin
    ON users (platform_admin)
    WHERE platform_admin = TRUE;
