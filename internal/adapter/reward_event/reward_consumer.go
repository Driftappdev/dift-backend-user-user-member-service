package nats

import (
	"context"
	"encoding/json"

	rewardpb "dift_user_insentive/user-member-service/proto/pb"

	port "dift_user_insentive/user-member-service/internal/interface"
)

type RewardConsumer struct {
	memberService port.MemberService
}

func NewRewardConsumer(
	s port.MemberService,
) *RewardConsumer {

	return &RewardConsumer{
		memberService: s,
	}
}

func (c *RewardConsumer) Handle(
	ctx context.Context,
	data []byte,
) error {

	var evt rewardpb.RewardPointEarned

	err := json.Unmarshal(data, &evt)
	if err != nil {
		return err
	}

	err = c.memberService.HandleRewardPoint(
		ctx,
		evt.UserId,
		evt.Point,
	)

	if err != nil {
		return err
	}

	return nil
}
