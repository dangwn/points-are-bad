package prediction

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func updatePredictionsHandler(p *platform.PABApi, c *gin.Context) {
	var userId schema.UserId
	if err := c.BindQuery(&userId); err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var preds []schema.UserPrediction
	if err := c.BindJSON(&preds); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := p.Driver.UpdateUserPredictions(userId.Id, preds)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("User [" + userId.Id + "] updated predictions")
}
