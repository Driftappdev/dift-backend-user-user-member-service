package port

import (
	"context"

	"dift_user_insentive/user-member-service/internal/model"
)

type MemberRepository interface {

	//------------------------------------------------
	// Member CRUD
	//------------------------------------------------

	GetByUserID(
		ctx context.Context,
		userID string,
	) (*model.Member, error)

	Create(
		ctx context.Context,
		m *model.Member,
	) error

	Update(
		ctx context.Context,
		m *model.Member,
	) error

	//------------------------------------------------
	// Point Transaction
	//------------------------------------------------

	UpdatePointTx(
		ctx context.Context,
		userID string,
		point int64,
	) (*model.Member, error)

	//------------------------------------------------
	// Leaderboard
	//------------------------------------------------

	GetLeaderboard(
		ctx context.Context,
		limit int,
	) ([]*model.Member, error)

	//------------------------------------------------
	// Event Idempotency
	//------------------------------------------------

	IsEventProcessed(
		ctx context.Context,
		eventID string,
	) (bool, error)

	MarkEventProcessed(
		ctx context.Context,
		eventID string,
	) error
}
