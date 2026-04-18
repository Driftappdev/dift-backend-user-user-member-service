package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	dbPing   func() error
	natsPing func() error
}

func NewHealthHandler(
	dbPing func() error,
	natsPing func() error,
) *HealthHandler {

	return &HealthHandler{
		dbPing:   dbPing,
		natsPing: natsPing,
	}
}

func (h *HealthHandler) Health(
	c *gin.Context,
) {

	if err := h.dbPing(); err != nil {

		c.JSON(
			http.StatusServiceUnavailable,
			gin.H{
				"status": "database_down",
			},
		)

		return
	}

	if err := h.natsPing(); err != nil {

		c.JSON(
			http.StatusServiceUnavailable,
			gin.H{
				"status": "nats_down",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"status": "ok",
		},
	)
}
