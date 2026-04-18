-- =========================================
-- constraints
-- =========================================

ALTER TABLE members
ADD CONSTRAINT chk_total_point_positive
CHECK (total_point >= 0);

ALTER TABLE members
ADD CONSTRAINT chk_lifetime_point_positive
CHECK (lifetime_point >= 0);