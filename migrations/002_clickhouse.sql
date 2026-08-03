-- TrustLayerOS ClickHouse Analytics Schema
-- Migration: 002_clickhouse
-- Run against the ClickHouse server (port 8123 / HTTP or 9000 / native)

-- ─── Events analytics table ───────────────────────────────────────────────────
-- High-volume append-only store for trust events.
-- Partitioned by month, sorted by (org_id, session_id, timestamp) for fast queries.

CREATE TABLE IF NOT EXISTS trustlayer_analytics.events
(
    id          String,
    session_id  String,
    org_id      String,
    type        LowCardinality(String),
    data        String,          -- JSON blob
    processed   UInt8 DEFAULT 0,
    timestamp   DateTime64(3, 'UTC'),
    created_at  DateTime64(3, 'UTC') DEFAULT now64()
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (org_id, session_id, timestamp)
TTL timestamp + INTERVAL 1 YEAR
SETTINGS index_granularity = 8192;

-- ─── Trust history analytics ──────────────────────────────────────────────────
-- Time-series of trust and risk scores per session.

CREATE TABLE IF NOT EXISTS trustlayer_analytics.trust_history
(
    id          String,
    session_id  String,
    org_id      String,
    user_id     String,
    trust_score Float32,
    risk_score  Float32,
    session_type LowCardinality(String),
    created_at  DateTime64(3, 'UTC') DEFAULT now64()
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(created_at)
ORDER BY (org_id, created_at, session_id)
TTL created_at + INTERVAL 2 YEAR
SETTINGS index_granularity = 8192;

-- ─── Session analytics ────────────────────────────────────────────────────────
-- Aggregated session-level data for dashboard analytics.

CREATE TABLE IF NOT EXISTS trustlayer_analytics.sessions
(
    id              String,
    org_id          String,
    user_id         String,
    type            LowCardinality(String),
    status          LowCardinality(String),
    trust_score     Nullable(Float32),
    risk_score      Nullable(Float32),
    event_count     UInt32 DEFAULT 0,
    modules         Array(String),
    duration_ms     Nullable(UInt64),  -- completed_at - created_at
    created_at      DateTime64(3, 'UTC'),
    completed_at    Nullable(DateTime64(3, 'UTC'))
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(created_at)
ORDER BY (org_id, created_at)
TTL created_at + INTERVAL 2 YEAR
SETTINGS index_granularity = 8192;

-- ─── Risk signals analytics ───────────────────────────────────────────────────
-- Flattened risk factor counts for trend analysis and model feedback.

CREATE TABLE IF NOT EXISTS trustlayer_analytics.risk_signals
(
    session_id  String,
    org_id      String,
    factor      LowCardinality(String),
    risk_level  LowCardinality(String),
    risk_score  Float32,
    recorded_at DateTime64(3, 'UTC') DEFAULT now64()
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(recorded_at)
ORDER BY (org_id, factor, recorded_at)
TTL recorded_at + INTERVAL 1 YEAR
SETTINGS index_granularity = 8192;

-- ─── Materialised views ───────────────────────────────────────────────────────
-- Daily aggregates for the dashboard overview charts.

CREATE TABLE IF NOT EXISTS trustlayer_analytics.daily_stats
(
    org_id          String,
    date            Date,
    total_sessions  UInt64,
    flagged_sessions UInt64,
    avg_trust_score Float32,
    avg_risk_score  Float32,
    high_risk_count UInt64
)
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(date)
ORDER BY (org_id, date)
SETTINGS index_granularity = 8192;

CREATE MATERIALIZED VIEW IF NOT EXISTS trustlayer_analytics.mv_daily_stats
TO trustlayer_analytics.daily_stats
AS
SELECT
    org_id,
    toDate(created_at)              AS date,
    count()                         AS total_sessions,
    countIf(risk_score >= 70)       AS flagged_sessions,
    avg(trust_score)                AS avg_trust_score,
    avg(risk_score)                 AS avg_risk_score,
    countIf(risk_score >= 80)       AS high_risk_count
FROM trustlayer_analytics.sessions
WHERE status = 'completed'
GROUP BY org_id, date;
