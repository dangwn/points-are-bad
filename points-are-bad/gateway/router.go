package gateway

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

// BuildRouter creates the main API router with all endpoint handlers registered.
func BuildRouter() *platform.PABRouter {
	router := platform.NewRouter("")

	router.AddHandler("POST", "/auth/create", createUserHandler)
	router.AddHandler("DELETE", "/auth/delete", deleteUserHandler)
	router.AddHandler("POST", "/auth/login", loginHandler)
	router.AddHandler("DELETE", "/auth/logout", logoutHandler)
	router.AddHandler("POST", "/auth/refresh", refreshTokensHandler)
	router.AddHandler("POST", "/auth/verify", sendVerificationMessageHandler)
	router.AddHandler("GET", "/auth/verify/check", checkVerificationTokenHandler)
	router.AddHandler("GET", "/auth/display", displayUserHandler)
	router.AddHandler("PUT", "/auth/update/username", updateUsernameHandler)
	router.AddHandler("PUT", "/auth/update/password", updatePasswordHandler)

	router.AddHandler("GET", "/match", getMatchesHandler)
	router.AddHandler("GET", "/match/day/all", getAllMatchDaysHandler)
	router.AddHandler("GET", "/match/day", getMatchesByMatchDayHandler)
	router.AddHandler("GET", "/match/day/current-next", getCurrentNextMatchDayHandler)
	router.AddHandler("POST", "/match", createMatchHandler)
	router.AddHandler("PUT", "/match", updateMatchHandler)
	router.AddHandler("DELETE", "/match", deleteMatchHandler)
	router.AddHandler("GET", "/match/full", getFullMatchesHandler)
	router.AddHandler("GET", "/match/full/day", getFullMatchesByMatchDayHandler)

	router.AddHandler("GET", "/points", getPlayerPointsHandler)
	router.AddHandler("GET", "/points/leaderboard", getLeaderboardHandler)
	router.AddHandler("POST", "/points/calculate", calculatePointsHandler)

	router.AddHandler("GET", "/prediction", getPlayerPredictionsHandler)
	router.AddHandler("GET", "/prediction/day", getPlayerPredictionsByMatchDayHandler)
	router.AddHandler("GET", "/prediction/config", getPredictionConfigHandler)
	router.AddHandler("PUT", "/prediction", updatePlayerPredictionsHandler)

	router.AddHandler("GET", "/admin/users", getAdminUsersHandler)
	router.AddHandler("POST", "/admin/users", createAdminUserHandler)
	router.AddHandler("PUT", "/admin/users/password", updateAdminUserPasswordHandler)
	router.AddHandler("PUT", "/admin/matches/cutoff", updatePredictionCutoffHandler)

	router.AddHandler("GET", "/admin/teams", getTeamsHandler)
	router.AddHandler("POST", "/admin/teams", createTeamHandler)
	router.AddHandler("PUT", "/admin/teams", updateTeamHandler)
	router.AddHandler("DELETE", "/admin/teams", deleteTeamHandler)
	router.AddHandler("POST", "/admin/teams/upload", uploadTeamsHandler)

	router.AddHandler("GET", "/admin/predict/status", getPredictStatusHandler)
	router.AddHandler("POST", "/admin/predict/refresh", refreshPredictorHandler)
	router.AddHandler("POST", "/admin/predict", postPredictHandler)

	return router
}
