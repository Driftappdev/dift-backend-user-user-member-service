package port

import (
	"context"

	"dift_user_insentive/user-member-service/internal/model"
)

type MemberProducer interface {
	PublishRankChanged(
		ctx context.Context,
		member *model.Member,
		oldRank string,
	) error
}
