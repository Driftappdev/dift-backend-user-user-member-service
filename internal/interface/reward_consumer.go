package port

import (
	"context"

	"dift_user_insentive/user-member-service/internal/model"
)

type RewardConsumer interface {
	Handle(
		ctx context.Context,
		event *model.RewardPointEarned,
	) error
}
