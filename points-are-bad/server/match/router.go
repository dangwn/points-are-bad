package match

import (
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func CreateMatchRouter() *platform.PABRouter {
	router := platform.NewRouter("/v1/match")

	router.AddHandler("GET", "", getMatchesHandler)
	router.AddHandler("POST", "", createMatchHandler)
	router.AddHandler("PUT", "", updateMatchHandler)
	router.AddHandler("DELETE", "", deleteMatchHandler)
	router.AddHandler("GET", "/full", getFullMatchesHandler)

	return router
}
