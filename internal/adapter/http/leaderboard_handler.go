package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	memberdto "dift_user_insentive/user-member-service/internal/dto/member"
)

func (h *MemberHandler) GetLeaderboard(
	c *gin.Context,
) {

	limitStr := c.DefaultQuery(
		"limit",
		"10",
	)

	limit, err := strconv.Atoi(limitStr)
	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "invalid limit"},
		)

		return
	}

	list, err := h.svc.GetLeaderboard(
		c.Request.Context(),
		limit,
	)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	resp := make([]interface{}, 0, len(list))

	for _, m := range list {

		resp = append(
			resp,
			memberdto.ToProto(m),
		)
	}

	c.JSON(
		http.StatusOK,
		resp,
	)
}
