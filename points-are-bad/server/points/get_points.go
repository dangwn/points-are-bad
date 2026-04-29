package points

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func getPointsHandler(p *platform.PABApi, c *gin.Context) {
	var userId schema.UserId
	if err := c.BindQuery(&userId); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	points, err := p.Driver.GetPointsByUserId(userId.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, points)
}
