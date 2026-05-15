package gateway

import (
	"net/http"
	"regexp"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

const maxAdminUserSearchLength = 256

// getAdminUsersHandler returns paginated users for admin tooling with optional regex search.
// @Summary Get admin users
// @Tags admin
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Result limit"
// @Param offset query int false "Result offset"
// @Param search query string false "Regex search for username/phone number"
// @Success 200 {array} schema.AdminUser
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /admin/users [get]
func getAdminUsersHandler(p *platform.PABApi, c *gin.Context) {
	var query schema.AdminUserQuery
	if err := c.BindQuery(&query); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if query.Limit == 0 {
		query.Limit = 5
	}
	if query.Search != "" {
		if len(query.Search) > maxAdminUserSearchLength {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		if _, err := regexp.Compile(query.Search); err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			p.Logger.Debug(err)
			return
		}
	}

	adminUsers, err := p.Driver.GetAdminUsers(c.Request.Context(), query.Limit, query.Offset, query.Search)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, adminUsers)
}

// updateAdminUserPasswordHandler updates a user's password by phone number for admin tooling.
// @Summary Admin update user password
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Param payload body schema.AdminUpdatePassword true "Admin password update payload"
// @Success 202 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 403 {string} string
// @Router /admin/users/password [put]
func updateAdminUserPasswordHandler(p *platform.PABApi, c *gin.Context) {
	var payload schema.AdminUpdatePassword
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	payload.PhoneNumber = canonicalizePhoneNumber(payload.PhoneNumber)
	if payload.PhoneNumber == "" || payload.NewPassword == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if err := p.Driver.UpdatePasswordByPhoneNumber(c.Request.Context(), payload.PhoneNumber, payload.NewPassword); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}

// createAdminUserHandler creates a user directly from admin tooling.
// @Summary Admin create user
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.AdminCreateUser true "Admin create user payload"
// @Success 201 {object} schema.AdminUser
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 403 {string} string
// @Failure 500 {string} string
// @Router /admin/users [post]
func createAdminUserHandler(p *platform.PABApi, c *gin.Context) {
	var payload schema.AdminCreateUser
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	payload.PhoneNumber = canonicalizePhoneNumber(payload.PhoneNumber)
	if payload.Username == "" || payload.PhoneNumber == "" || payload.Password == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	user, err := p.Driver.CreateAdminUser(c.Request.Context(), payload.Username, payload.PhoneNumber, payload.Password, payload.IsAdmin)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.PopulatePredictionsByUserID(c.Request.Context(), user.Id); err != nil {
		if delErr := p.Driver.DeleteUserByID(c.Request.Context(), user.Id); delErr != nil {
			p.Logger.Debug(delErr)
		}
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusCreated, schema.AdminUser{
		Username:    user.Username,
		PhoneNumber: user.PhoneNumber,
		Points:      user.Points,
	})
}

// updatePredictionCutoffHandler updates the prediction cutoff hours before kickoff.
// @Summary Update prediction cutoff
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.PredictionCutoffConfig true "Prediction cutoff config"
// @Success 202 {object} schema.PredictionCutoffConfig
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Router /admin/matches/cutoff [put]
func updatePredictionCutoffHandler(p *platform.PABApi, c *gin.Context) {
	var payload schema.PredictionCutoffConfig
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if payload.PredictionCutoffHoursBefore < 0 {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	p.SetPredictionCutoffHoursBefore(payload.PredictionCutoffHoursBefore)
	c.JSON(http.StatusAccepted, schema.PredictionCutoffConfig{
		PredictionCutoffHoursBefore: p.GetPredictionCutoffHoursBefore(),
		AcceptNewUsers:              p.GetAcceptNewUsers(),
	})
}

// updateNewUserAcceptanceHandler toggles whether new user signups are accepted.
// @Summary Update new user acceptance
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.AcceptNewUsersConfig true "Accept new users config"
// @Success 202 {object} schema.PredictionCutoffConfig
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Router /admin/users/acceptance [put]
func updateNewUserAcceptanceHandler(p *platform.PABApi, c *gin.Context) {
	var payload schema.AcceptNewUsersConfig
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	p.SetAcceptNewUsers(payload.AcceptNewUsers)
	c.JSON(http.StatusAccepted, schema.PredictionCutoffConfig{
		PredictionCutoffHoursBefore: p.GetPredictionCutoffHoursBefore(),
		AcceptNewUsers:              p.GetAcceptNewUsers(),
	})
}
