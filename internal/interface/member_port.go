package port

import (
	"context"

	"dift_user_insentive/user-member-service/internal/model"
)

type MemberService interface {
	GetMember(
		ctx context.Context,
		userID string,
	) (*model.Member, error)

	GetLeaderboard(
		ctx context.Context,
		limit int,
	) ([]*model.Member, error)

	HandleRewardPoint(
		ctx context.Context,
		userID string,
		totalPoint int64,
	) error
}
