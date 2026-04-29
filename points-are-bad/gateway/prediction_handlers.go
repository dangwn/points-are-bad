package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func getPlayerPredictionsHandler(p *platform.PABApi, c *gin.Context) {
	user, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	preds, err := p.Driver.GetUserPredictionsById(user.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, preds)
}

func updatePlayerPredictionsHandler(p *platform.PABApi, c *gin.Context) {
	user, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	var preds []schema.UserPrediction
	if err := c.BindJSON(&preds); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.UpdateUserPredictions(user.Id, preds); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("User [" + user.Id + "] updated predictions")
}
