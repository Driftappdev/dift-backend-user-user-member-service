package event

import (
	"dift_user_insentive/user-member-service/internal/model"

	consumerpb "dift_user_insentive/user-member-service/proto/pb/memberconsumer"
)

func RewardEarnedToModel(
	evt *consumerpb.RewardPointEarned,
) *model.Member {

	return &model.Member{
		UserID:     evt.UserId,
		TotalPoint: evt.Point,
	}
}
