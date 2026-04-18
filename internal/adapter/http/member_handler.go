package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	memberdto "dift_user_insentive/user-member-service/internal/dto/member"
	port "dift_user_insentive/user-member-service/internal/interface"
)

type MemberHandler struct {
	svc port.MemberService
}

func NewMemberHandler(
	s port.MemberService,
) *MemberHandler {
	return &MemberHandler{svc: s}
}

func NewLeaderboardHandler(
	s port.MemberService,
) *MemberHandler {
	return &MemberHandler{svc: s}
}

func (h *MemberHandler) GetMember(
	c *gin.Context,
) {

	userID := c.Param("user_id")

	member, err := h.svc.GetMember(
		c.Request.Context(),
		userID,
	)

	if err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{"error": err.Error()},
		)

		return
	}

	resp := memberdto.ToProto(member)

	c.ProtoBuf(
		http.StatusOK,
		resp,
	)
}
