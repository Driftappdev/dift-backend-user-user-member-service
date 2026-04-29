package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	repo "dift_user_insentive/user-member-service/internal/interface"
	"dift_user_insentive/user-member-service/internal/model"
)

const (
	queryGetByUserID = `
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
`

	queryInsert = `
INSERT INTO members
(
	user_id,
	rank,
	total_point,
	lifetime_point,
	tier_updated_at,
	created_at,
	updated_at
)
VALUES ($1,$2,$3,$4,$5,$6,$7)
`

	queryUpdate = `
UPDATE members
SET
	rank=$1,
	total_point=$2,
	lifetime_point=$3,
	tier_updated_at=$4,
	updated_at=$5
WHERE user_id=$6
`
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(
	db *sql.DB,
) repo.MemberRepository {

	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) GetByUserID(
	ctx context.Context,
	userID string,
) (*model.Member, error) {

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	m := &model.Member{}

	err := r.db.QueryRowContext(
		ctx,
		queryGetByUserID,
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

		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrMemberNotFound
		}

		return nil, fmt.Errorf("get member failed: %w", err)
	}

	return m, nil
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	m *model.Member,
) error {

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(
		ctx,
		queryInsert,
		m.UserID,
		m.Rank,
		m.TotalPoint,
		m.LifetimePoint,
		m.TierUpdatedAt,
		m.CreatedAt,
		m.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create member failed: %w", err)
	}

	return nil
}

func (r *PostgresRepository) Update(
	ctx context.Context,
	m *model.Member,
) error {

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(
		ctx,
		queryUpdate,
		m.Rank,
		m.TotalPoint,
		m.LifetimePoint,
		m.TierUpdatedAt,
		m.UpdatedAt,
		m.UserID,
	)

	if err != nil {
		return fmt.Errorf("update member failed: %w", err)
	}

	return nil
}
