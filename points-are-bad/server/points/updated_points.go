package points

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/server/config"
)

func calculatePointsHandler(p *platform.PABApi, c *gin.Context) {
	if err := p.Driver.UpdatePoints(config.NULL_PREDICTION_PENALTY); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}
