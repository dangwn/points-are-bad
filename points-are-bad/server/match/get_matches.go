package match

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func getMatchesHandler(p *platform.PABApi, c *gin.Context) {
	var dr schema.DateRange
	if err := c.BindQuery(&dr); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": "could not bind date range object"},
		)
		return
	}

	matches, err := p.Driver.GetMatchInfoInDateRange(dr.StartDate, dr.EndDate)
	if err != nil {
		c.AbortWithStatusJSON(
			http.StatusInternalServerError, gin.H{
				"error": "could not get match info from db",
			})
		return
	}

	c.JSON(http.StatusOK, matches)
}

func getFullMatchesHandler(p *platform.PABApi, c *gin.Context) {
	var dr schema.DateRange
	if err := c.BindQuery(&dr); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": "could not bind date range object"},
		)
		return
	}

	matches, err := p.Driver.GetMatchesInDateRange(dr.StartDate, dr.EndDate)
	if err != nil {
		c.AbortWithStatusJSON(
			http.StatusInternalServerError, gin.H{
				"error": "could not get match info from db",
			})
		return
	}

	c.JSON(http.StatusOK, matches)
}
