package auth

import (
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func CreateAuthRouter() *platform.PABRouter {
	router := platform.NewRouter("/v1")

	router.AddHandler("POST", "/create", newUserHandler)
	router.AddHandler("POST", "/login", loginHandler)
	router.AddHandler("POST", "/refresh", refreshHandler)
	router.AddHandler("POST", "/verify", verifyNewUserHandler)
	router.AddHandler("POST", "/delete", deleteUserHandler)
	router.AddHandler("PUT", "/update/username", updateUsernameHandler)
	router.AddHandler("PUT", "/update/password", updatePasswordHandler)

	return router
}
