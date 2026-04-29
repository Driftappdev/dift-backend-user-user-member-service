package port

import (
	"context"
	"dift_user_insentive/user-member-service/internal/model"
)

type MemberUsecase interface {
	HandleRewardPoint(
		ctx context.Context,
		userID string,
		totalPoint int64,
	) error

	GetMember(
		ctx context.Context,
		userID string,
	) (*model.Member, error)
}
