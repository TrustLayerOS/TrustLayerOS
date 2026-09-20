-- Privacy + org-scoped soft uniqueness (Track C / public-readiness)
-- Safe to re-run: IF NOT EXISTS / ADD COLUMN IF NOT EXISTS.

ALTER TABLE retention_policies
    ADD COLUMN IF NOT EXISTS store_raw_media BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN retention_policies.store_raw_media IS
    'When false (default), strip image_b64/audio_b64/audio_pcm after server scoring. Opt-in only.';

-- Org-scoped repeat-attacker signals (NOT global proof-of-personhood).
-- Keys are hashed device / behavior fingerprints scoped to one organization.
CREATE TABLE IF NOT EXISTS org_attacker_signals (
    id              VARCHAR(64)  PRIMARY KEY,
    organization_id VARCHAR(64)  NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    signal_type     VARCHAR(32)  NOT NULL,  -- device | behavior
    signal_key      VARCHAR(255) NOT NULL,
    risk_score      NUMERIC(5,2) NOT NULL DEFAULT 50.0,
    hit_count       INT          NOT NULL DEFAULT 1,
    last_session_id VARCHAR(64),
    last_seen_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, signal_type, signal_key)
);

CREATE INDEX IF NOT EXISTS idx_org_attacker_org
    ON org_attacker_signals (organization_id, last_seen_at DESC);

CREATE INDEX IF NOT EXISTS idx_org_attacker_key
    ON org_attacker_signals (organization_id, signal_type, signal_key);
