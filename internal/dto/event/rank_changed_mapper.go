package event

import (
	"dift_user_insentive/user-member-service/internal/model"

	producerpb "dift_user_insentive/user-member-service/proto/pb/memberproducer"
)

func RankChangedToProto(
	member *model.Member,
	oldRank string,
) *producerpb.MemberRankChanged {

	return &producerpb.MemberRankChanged{
		UserId:     member.UserID,
		OldRank:    oldRank,
		NewRank:    member.Rank,
		TotalPoint: member.TotalPoint,
	}
}
