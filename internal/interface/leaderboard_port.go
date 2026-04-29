package port

import (
	"context"

	"dift_user_insentive/user-member-service/internal/model"
)

type LeaderboardRepository interface {

	// ------------------------------------------------
	// Top Leaderboard
	// ------------------------------------------------

	GetTopMembers(
		ctx context.Context,
		limit int,
	) ([]*model.Member, error)

	// ------------------------------------------------
	// Get Member Rank
	// ------------------------------------------------

	GetMemberRank(
		ctx context.Context,
		userID string,
	) (int, error)

	// ------------------------------------------------
	// Leaderboard Around User
	// ------------------------------------------------

	GetAroundMember(
		ctx context.Context,
		userID string,
		limit int,
	) ([]*model.Member, error)
}
