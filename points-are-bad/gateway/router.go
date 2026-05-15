package gateway

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

// BuildRouters returns routers split by authentication level.
func BuildRouters() []*platform.PABRouter {
	public := platform.NewRouter("")
	authenticated := platform.NewRouter("", RequireAuthenticatedUserMiddleware())
	admin := platform.NewRouter("", RequireAdminUserMiddleware())

	// Public routes
	public.AddHandler("POST", "/auth/login", loginHandler)
	public.AddHandler("DELETE", "/auth/logout", logoutHandler)
	public.AddHandler("POST", "/auth/refresh", refreshTokensHandler)
	public.AddHandler("POST", "/auth/verify", sendVerificationMessageHandler)
	public.AddHandler("GET", "/auth/verify/check", checkVerificationTokenHandler)
	public.AddHandler("POST", "/auth/create", createUserHandler)
	public.AddHandler("GET", "/match", getMatchesHandler)
	public.AddHandler("GET", "/match/day/all", getAllMatchDaysHandler)
	public.AddHandler("GET", "/match/day", getMatchesByMatchDayHandler)
	public.AddHandler("GET", "/match/day/current-next", getCurrentNextMatchDayHandler)
	public.AddHandler("GET", "/points/leaderboard", getLeaderboardHandler)
	public.AddHandler("GET", "/prediction/config", getPredictionConfigHandler)

	// Authenticated routes
	authenticated.AddHandler("DELETE", "/auth/delete", deleteUserHandler)
	authenticated.AddHandler("GET", "/auth/display", displayUserHandler)
	authenticated.AddHandler("PUT", "/auth/update/username", updateUsernameHandler)
	authenticated.AddHandler("PUT", "/auth/update/password", updatePasswordHandler)
	authenticated.AddHandler("GET", "/points", getPlayerPointsHandler)
	authenticated.AddHandler("GET", "/prediction", getPlayerPredictionsHandler)
	authenticated.AddHandler("GET", "/prediction/day", getPlayerPredictionsByMatchDayHandler)
	authenticated.AddHandler("PUT", "/prediction", updatePlayerPredictionsHandler)

	// Admin routes
	admin.AddHandler("GET", "/admin/users", getAdminUsersHandler)
	admin.AddHandler("POST", "/admin/users", createAdminUserHandler)
	admin.AddHandler("PUT", "/admin/users/password", updateAdminUserPasswordHandler)
	admin.AddHandler("PUT", "/admin/matches/cutoff", updatePredictionCutoffHandler)
	admin.AddHandler("PUT", "/admin/users/acceptance", updateNewUserAcceptanceHandler)
	admin.AddHandler("GET", "/admin/teams", getTeamsHandler)
	admin.AddHandler("POST", "/admin/teams", createTeamHandler)
	admin.AddHandler("PUT", "/admin/teams", updateTeamHandler)
	admin.AddHandler("DELETE", "/admin/teams", deleteTeamHandler)
	admin.AddHandler("POST", "/admin/teams/upload", uploadTeamsHandler)
	admin.AddHandler("POST", "/match", createMatchHandler)
	admin.AddHandler("PUT", "/match", updateMatchHandler)
	admin.AddHandler("DELETE", "/match", deleteMatchHandler)
	admin.AddHandler("GET", "/match/full", getFullMatchesHandler)
	admin.AddHandler("GET", "/match/full/day", getFullMatchesByMatchDayHandler)
	admin.AddHandler("POST", "/points/calculate", calculatePointsHandler)

	return []*platform.PABRouter{public, authenticated, admin}
}
