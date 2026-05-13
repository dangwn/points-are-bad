package gateway

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

// getTeamsHandler returns all teams ordered by name.
// @Summary Get all teams
// @Tags admin
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {array} schema.Team
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /admin/teams [get]
func getTeamsHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	teams, err := p.Driver.GetAllTeams(c.Request.Context())
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, teams)
}

// createTeamHandler creates a new team.
// @Summary Create team
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.NewTeam true "New team payload"
// @Success 201 {object} schema.Team
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /admin/teams [post]
func createTeamHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var body schema.NewTeam
	if err := c.BindJSON(&body); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if body.TeamName == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	team, err := p.Driver.CreateTeam(c.Request.Context(), body.TeamName, body.AtkStrength, body.DefStrength)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusCreated, team)
}

// updateTeamHandler updates an existing team.
// @Summary Update team
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.Team true "Team update payload"
// @Success 200 {object} schema.Team
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /admin/teams [put]
func updateTeamHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var body schema.Team
	if err := c.BindJSON(&body); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if body.Id == "" || body.TeamName == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if err := p.Driver.UpdateTeam(c.Request.Context(), body); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, body)
}

// deleteTeamHandler deletes a team by ID.
// @Summary Delete team
// @Tags admin
// @Security ApiKeyAuth
// @Param team_id query string true "Team ID"
// @Success 200 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /admin/teams [delete]
func deleteTeamHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var query schema.TeamIdOnly
	if err := c.BindQuery(&query); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if query.Id == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if err := p.Driver.DeleteTeamByID(c.Request.Context(), query.Id); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "team deleted"})
}
