package gateway

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

// uploadTeamsHandler accepts a CSV file and upserts teams.
// @Summary Upload teams CSV
// @Tags admin
// @Security ApiKeyAuth
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "CSV file"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /admin/teams/upload [post]
func uploadTeamsHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	f, err := file.Open()
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}
	defer f.Close()

	reader := csv.NewReader(f)

	header, err := reader.Read()
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if len(header) != 3 || header[0] != "team_name" || header[1] != "atk_strength" || header[2] != "def_strength" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid CSV header: expected team_name,atk_strength,def_strength"})
		return
	}

	var validTeams []schema.Team
	var parseErrors []string

	for lineNum := 2; ; lineNum++ {
		record, err := reader.Read()
		if err != nil {
			break
		}

		if len(record) != 3 {
			parseErrors = append(parseErrors, fmt.Sprintf("line %d: expected 3 columns", lineNum))
			continue
		}

		teamName := strings.TrimSpace(record[0])
		if teamName == "" || len(teamName) > 64 {
			parseErrors = append(parseErrors, fmt.Sprintf("line %d: invalid team_name", lineNum))
			continue
		}

		atk, err := strconv.ParseFloat(strings.TrimSpace(record[1]), 64)
		if err != nil || atk < 0 {
			parseErrors = append(parseErrors, fmt.Sprintf("line %d: invalid atk_strength", lineNum))
			continue
		}

		def, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
		if err != nil || def < 0 {
			parseErrors = append(parseErrors, fmt.Sprintf("line %d: invalid def_strength", lineNum))
			continue
		}

		validTeams = append(validTeams, schema.Team{
			Id:          uuid.NewString(),
			TeamName:    teamName,
			AtkStrength: atk,
			DefStrength: def,
		})
	}

	if len(validTeams) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid rows in CSV", "errors": parseErrors})
		return
	}

	upserted, err := p.Driver.UpsertTeams(c.Request.Context(), validTeams)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"upserted": upserted,
		"skipped":  len(parseErrors),
		"errors":   parseErrors,
	})
}
