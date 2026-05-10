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
	router.AddHandler("POST", "/auth/verify", sendVerificationWhatsAppHandler)
	router.AddHandler("GET", "/auth/display", displayUserHandler)
	router.AddHandler("PUT", "/auth/update/username", updateUsernameHandler)
	router.AddHandler("PUT", "/auth/update/password", updatePasswordHandler)

	router.AddHandler("GET", "/match", getMatchesHandler)
	router.AddHandler("GET", "/match/day/current-next", getCurrentNextMatchDayHandler)
	router.AddHandler("POST", "/match", createMatchHandler)
	router.AddHandler("PUT", "/match", updateMatchHandler)
	router.AddHandler("DELETE", "/match", deleteMatchHandler)
	router.AddHandler("GET", "/match/full", getFullMatchesHandler)

	router.AddHandler("GET", "/points", getPlayerPointsHandler)
	router.AddHandler("GET", "/points/leaderboard", getLeaderboardHandler)
	router.AddHandler("POST", "/points/calculate", calculatePointsHandler)

	router.AddHandler("GET", "/prediction", getPlayerPredictionsHandler)
	router.AddHandler("PUT", "/prediction", updatePlayerPredictionsHandler)

	router.AddHandler("GET", "/admin/users", getAdminUsersHandler)
	router.AddHandler("POST", "/admin/users", createAdminUserHandler)
	router.AddHandler("PUT", "/admin/users/password", updateAdminUserPasswordHandler)
	router.AddHandler("GET", "/admin/whatsapp/status", getWhatsAppStatusHandler)
	router.AddHandler("POST", "/admin/whatsapp/pair-code", postWhatsAppPairCodeHandler)
	router.AddHandler("POST", "/admin/whatsapp/reset", postWhatsAppResetHandler)

	router.AddHandler("POST", "/internal/whatsapp/verify", internalWhatsAppVerifyHandler)

	return router
}
