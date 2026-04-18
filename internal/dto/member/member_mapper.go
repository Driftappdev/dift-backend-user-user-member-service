package member

import (
	"dift_user_insentive/user-member-service/internal/model"

	memberpb "dift_user_insentive/user-member-service/proto/pb/member"
)

func ToProto(
	m *model.Member,
) *memberpb.Member {

	return &memberpb.Member{
		UserId:        m.UserID,
		Rank:          m.Rank,
		TotalPoint:    m.TotalPoint,
		LifetimePoint: m.LifetimePoint,
	}
}
