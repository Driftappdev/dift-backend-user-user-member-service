-- =========================================
-- members table
-- =========================================

CREATE TABLE IF NOT EXISTS members
(
    user_id TEXT PRIMARY KEY,

    rank VARCHAR(50) NOT NULL,

    total_point BIGINT NOT NULL DEFAULT 0,

    lifetime_point BIGINT NOT NULL DEFAULT 0,

    tier_updated_at TIMESTAMP NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);