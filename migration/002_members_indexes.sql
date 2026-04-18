-- =========================================
-- indexes for performance
-- =========================================

CREATE INDEX IF NOT EXISTS idx_members_rank
ON members(rank);

CREATE INDEX IF NOT EXISTS idx_members_total_point
ON members(total_point DESC);

CREATE INDEX IF NOT EXISTS idx_members_lifetime_point
ON members(lifetime_point DESC);