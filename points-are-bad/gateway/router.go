package gateway

import (
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func BuildRouter() *platform.PABRouter {
	router := platform.NewRouter("")

	// Auth routes
	router.AddHandler("POST", "/auth/create", createUserHandler)
	router.AddHandler("DELETE", "/auth/delete", deleteUserHandler)
	router.AddHandler("POST", "/auth/login", loginHandler)
	router.AddHandler("DELETE", "/auth/logout", logoutHandler)
	router.AddHandler("POST", "/auth/refresh", refreshTokensHandler)
	router.AddHandler("POST", "/auth/verify", sendVerificationEmailHandler)
	router.AddHandler("GET", "/auth/display", displayUserHandler)
	router.AddHandler("PUT", "/auth/update/username", updateUsernameHandler)
	router.AddHandler("PUT", "/auth/update/password", updatePasswordHandler)

	// Match routes
	router.AddHandler("GET", "/match", getMatchesHandler)
	router.AddHandler("POST", "/match", createMatchHandler)
	router.AddHandler("PUT", "/match", updateMatchHandler)
	router.AddHandler("DELETE", "/match", deleteMatchHandler)
	router.AddHandler("GET", "/match/full", getFullMatchesHandler)

	// Points routes
	router.AddHandler("GET", "/points", getPlayerPointsHandler)
	router.AddHandler("GET", "/points/leaderboard", getLeaderboardHandler)
	router.AddHandler("POST", "/points/calculate", calculatePointsHandler)

	// Prediction routes
	router.AddHandler("GET", "/prediction", getPlayerPredictionsHandler)
	router.AddHandler("PUT", "/prediction", updatePlayerPredictionsHandler)

	return router
}
