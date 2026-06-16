package gateway

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

// BuildRouters creates public/auth/admin routers with route-level middleware.
func BuildRouters() []*platform.PABRouter {
	publicRouter := platform.NewRouter("")
	authRouter := platform.NewRouter("", RequireAuthenticatedUserMiddleware())
	adminRouter := platform.NewRouter("", RequireAdminUserMiddleware())

	publicRouter.AddHandler("POST", "/auth/create", createUserHandler)
	publicRouter.AddHandler("POST", "/auth/login", loginHandler)
	publicRouter.AddHandler("DELETE", "/auth/logout", logoutHandler)
	publicRouter.AddHandler("POST", "/auth/refresh", refreshTokensHandler)
	publicRouter.AddHandler("POST", "/auth/verify", sendVerificationMessageHandler)
	publicRouter.AddHandler("GET", "/auth/verify/check", checkVerificationTokenHandler)

	authRouter.AddHandler("DELETE", "/auth/delete", deleteUserHandler)
	authRouter.AddHandler("GET", "/auth/display", displayUserHandler)
	authRouter.AddHandler("PUT", "/auth/update/username", updateUsernameHandler)
	authRouter.AddHandler("PUT", "/auth/update/password", updatePasswordHandler)

	publicRouter.AddHandler("GET", "/match", getMatchesHandler)
	publicRouter.AddHandler("GET", "/match/day/all", getAllMatchDaysHandler)
	publicRouter.AddHandler("GET", "/match/day", getMatchesByMatchDayHandler)
	publicRouter.AddHandler("GET", "/match/day/current-next", getCurrentNextMatchDayHandler)

	adminRouter.AddHandler("POST", "/match", createMatchHandler)
	adminRouter.AddHandler("PUT", "/match", updateMatchHandler)
	adminRouter.AddHandler("DELETE", "/match", deleteMatchHandler)
	adminRouter.AddHandler("GET", "/match/full", getFullMatchesHandler)
	adminRouter.AddHandler("GET", "/match/full/day", getFullMatchesByMatchDayHandler)

	authRouter.AddHandler("GET", "/points", getPlayerPointsHandler)
	publicRouter.AddHandler("GET", "/points/leaderboard", getLeaderboardHandler)
	adminRouter.AddHandler("POST", "/points/calculate", calculatePointsHandler)

	authRouter.AddHandler("GET", "/prediction", getPlayerPredictionsHandler)
	authRouter.AddHandler("GET", "/prediction/day", getPlayerPredictionsByMatchDayHandler)
	authRouter.AddHandler("GET", "/prediction/matrix", getPredictionMatrixHandler)
	publicRouter.AddHandler("GET", "/prediction/config", getPredictionConfigHandler)
	authRouter.AddHandler("PUT", "/prediction", updatePlayerPredictionsHandler)

	adminRouter.AddHandler("GET", "/admin/users", getAdminUsersHandler)
	adminRouter.AddHandler("POST", "/admin/users", createAdminUserHandler)
	adminRouter.AddHandler("PUT", "/admin/users/password", updateAdminUserPasswordHandler)
	adminRouter.AddHandler("PUT", "/admin/users/acceptance", updateNewUserAcceptanceHandler)
	adminRouter.AddHandler("PUT", "/admin/matches/cutoff", updatePredictionCutoffHandler)

	adminRouter.AddHandler("GET", "/admin/teams", getTeamsHandler)
	adminRouter.AddHandler("POST", "/admin/teams", createTeamHandler)
	adminRouter.AddHandler("PUT", "/admin/teams", updateTeamHandler)
	adminRouter.AddHandler("DELETE", "/admin/teams", deleteTeamHandler)
	adminRouter.AddHandler("POST", "/admin/teams/upload", uploadTeamsHandler)

	adminRouter.AddHandler("GET", "/admin/predict/status", getPredictStatusHandler)
	adminRouter.AddHandler("POST", "/admin/predict/refresh", refreshPredictorHandler)
	adminRouter.AddHandler("POST", "/admin/predict", postPredictHandler)

	return []*platform.PABRouter{publicRouter, authRouter, adminRouter}
}
