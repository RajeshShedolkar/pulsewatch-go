CREATE TABLE IF NOT EXISTS monitors (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    interval_seconds INTEGER NOT NULL DEFAULT 60,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    status TEXT NOT NULL DEFAULT 'unknown',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_monitors_enabled ON monitors (enabled);
CREATE INDEX IF NOT EXISTS idx_monitors_created_at ON monitors (created_at DESC);

CREATE TABLE IF NOT EXISTS check_results (
    id BIGSERIAL PRIMARY KEY,
    monitor_id BIGINT NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_up BOOLEAN NOT NULL,
    status_code INTEGER,
    latency_ms BIGINT NOT NULL,
    error_message TEXT
);

CREATE INDEX IF NOT EXISTS idx_check_results_monitor_time
    ON check_results (monitor_id, checked_at DESC);
