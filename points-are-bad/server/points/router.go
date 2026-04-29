package points

import (
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func CreatePointsRouter() *platform.PABRouter {
	router := platform.NewRouter("/v1/points")

	router.AddHandler("GET", "", getPointsHandler)
	router.AddHandler("GET", "/leaderboard", getLeaderboardHandler)
	router.AddHandler("POST", "/calculate", calculatePointsHandler)

	return router
}
