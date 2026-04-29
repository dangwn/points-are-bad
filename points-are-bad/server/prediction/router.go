package prediction

import (
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func CreatePredictionsRouter() *platform.PABRouter {
	router := platform.NewRouter("/v1/prediction")

	router.AddHandler("GET", "", getPredictionsHandler)
	router.AddHandler("PUT", "", updatePredictionsHandler)

	return router
}
