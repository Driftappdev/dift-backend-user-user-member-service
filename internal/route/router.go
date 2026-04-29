package http

import (
	"github.com/diftappdev/libpackage/adminshield"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type MemberEndpoints interface {
	GetMember(*gin.Context)
	GetLeaderboard(*gin.Context)
}

type HealthEndpoints interface {
	Health(*gin.Context)
}

func NewRouter(
	memberHandler MemberEndpoints,
	leaderboardHandler MemberEndpoints,
	healthHandler HealthEndpoints,
) *gin.Engine {

	r := gin.New()

	//------------------------------------------------
	// Middleware
	//------------------------------------------------

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	//------------------------------------------------
	// API
	//------------------------------------------------

	api := r.Group("/api")

	{
		// Member API
		api.GET(
			"/members/:user_id",
			memberHandler.GetMember,
		)

		// Leaderboard API
		api.GET(
			"/leaderboard",
			leaderboardHandler.GetLeaderboard,
		)
	}

	admin := r.Group("/api/v1/admin", adminshield.GinRequireRoles("SUPER_ADMIN", "ADMIN", "EDITOR", "VIEWER"))
	{
		admin.GET("/members/:user_id", memberHandler.GetMember)
		admin.GET("/leaderboard", leaderboardHandler.GetLeaderboard)
		admin.GET("/health", healthHandler.Health)
	}

	//------------------------------------------------
	// Health Check
	//------------------------------------------------

	r.GET(
		"/health",
		healthHandler.Health,
	)

	//------------------------------------------------
	// Metrics
	//------------------------------------------------

	r.GET(
		"/metrics",
		gin.WrapH(
			promhttp.Handler(),
		),
	)

	return r
}
