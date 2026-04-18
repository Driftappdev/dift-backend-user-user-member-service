package repository

import (
	"context"
	"dift_user_insentive/user-member-service/internal/model"
)

func (r *PostgresRepository) UpdatePointTx(
	ctx context.Context,
	userID string,
	point int64,
) (*model.Member, error) {

	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	var m model.Member

	err = tx.QueryRowContext(
		ctx,
		`
		SELECT
			user_id,
			rank,
			total_point,
			lifetime_point,
			tier_updated_at,
			created_at,
			updated_at
		FROM members
		WHERE user_id = $1
		FOR UPDATE
		`,
		userID,
	).Scan(
		&m.UserID,
		&m.Rank,
		&m.TotalPoint,
		&m.LifetimePoint,
		&m.TierUpdatedAt,
		&m.CreatedAt,
		&m.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	m.TotalPoint += point
	m.LifetimePoint += point

	_, err = tx.ExecContext(
		ctx,
		`
		UPDATE members
		SET
			total_point = $1,
			lifetime_point = $2,
			updated_at = NOW()
		WHERE user_id = $3
		`,
		m.TotalPoint,
		m.LifetimePoint,
		userID,
	)

	if err != nil {
		return nil, err
	}

	err = tx.Commit()

	if err != nil {
		return nil, err
	}

	return &m, nil
}
