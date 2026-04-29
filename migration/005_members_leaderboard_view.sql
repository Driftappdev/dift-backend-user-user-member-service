CREATE VIEW leaderboard AS
SELECT
    user_id,
    rank,
    total_point,
    RANK() OVER (ORDER BY total_point DESC) as position
FROM members;