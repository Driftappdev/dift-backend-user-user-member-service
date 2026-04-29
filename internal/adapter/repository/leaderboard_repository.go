package repository

import (
	"context"
	"time"

	"dift_user_insentive/user-member-service/internal/model"
)

const leaderboardQuery = `
SELECT
	user_id,
	rank,
	total_point
FROM members
ORDER BY total_point DESC
LIMIT $1
`

func (r *PostgresRepository) GetLeaderboard(
	ctx context.Context,
	limit int,
) ([]*model.Member, error) {

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(
		ctx,
		leaderboardQuery,
		limit,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var members []*model.Member

	for rows.Next() {

		m := &model.Member{}

		err := rows.Scan(
			&m.UserID,
			&m.Rank,
			&m.TotalPoint,
		)

		if err != nil {
			return nil, err
		}

		members = append(members, m)
	}

	return members, nil
}
