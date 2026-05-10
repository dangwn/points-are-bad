package gateway

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"regexp"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/whatsapp"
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
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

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
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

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
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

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

// getWhatsAppStatusHandler returns WhatsApp sender authentication status.
// @Summary Get WhatsApp auth status
// @Tags admin
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} schema.WhatsAppStatus
// @Failure 401 {string} string
// @Router /admin/whatsapp/status [get]
func getWhatsAppStatusHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	c.JSON(http.StatusOK, schema.WhatsAppStatus{Authenticated: p.VerificationSender.IsAuthenticated()})
}

// postWhatsAppPairCodeHandler creates a phone-link pairing code.
// @Summary Create WhatsApp phone-link pair code
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.WhatsAppPairCodeRequest true "WhatsApp pair code request"
// @Success 200 {object} schema.WhatsAppPairCode
// @Failure 503 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 409 {string} string
// @Failure 424 {string} string
// @Router /admin/whatsapp/pair-code [post]
func postWhatsAppPairCodeHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		p.Logger.Warning("admin whatsapp pair-code denied: non-admin request")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if !config.WhatsAppEnabled {
		p.Logger.Warning("admin whatsapp pair-code unavailable: whatsapp disabled via config")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "whatsapp disabled", "reason": "whatsapp_disabled"})
		return
	}

	var payload schema.WhatsAppPairCodeRequest
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	payload.PhoneNumber = canonicalizePhoneNumber(payload.PhoneNumber)
	if !isValidCanonicalPhoneNumber(payload.PhoneNumber) {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if p.VerificationSender.IsAuthenticated() {
		p.Logger.Info("admin whatsapp pair-code not returned: already authenticated")
		c.JSON(http.StatusConflict, gin.H{"error": "whatsapp already authenticated", "reason": "already_authenticated"})
		return
	}

	code, expiresIn, err := p.VerificationSender.CreatePhonePairingCode(payload.PhoneNumber)
	if err != nil {
		switch {
		case errors.Is(err, whatsapp.ErrPairingNotReady):
			c.JSON(http.StatusFailedDependency, gin.H{"error": "pairing not ready", "reason": p.VerificationSender.PairingReason()})
		case errors.Is(err, whatsapp.ErrAlreadyAuthenticated):
			c.JSON(http.StatusConflict, gin.H{"error": "whatsapp already authenticated", "reason": "already_authenticated"})
		case errors.Is(err, whatsapp.ErrWhatsAppDisabled):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "whatsapp disabled", "reason": "whatsapp_disabled"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create pair code", "reason": p.VerificationSender.PairingReason()})
		}
		p.Logger.Warning("admin whatsapp pair-code failed: " + err.Error())
		return
	}

	p.Logger.Info("admin whatsapp pair-code returned successfully")
	c.JSON(http.StatusOK, schema.WhatsAppPairCode{PairCode: code, ExpiresInSeconds: expiresIn})
}

// postWhatsAppResetHandler resets WhatsApp local auth and forces re-pairing.
// @Summary Reset WhatsApp authentication
// @Tags admin
// @Security ApiKeyAuth
// @Produce json
// @Success 202 {object} schema.WhatsAppResetResponse
// @Failure 401 {string} string
// @Failure 503 {string} string
// @Failure 500 {string} string
// @Router /admin/whatsapp/reset [post]
func postWhatsAppResetHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		p.Logger.Warning("admin whatsapp reset denied: non-admin request")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	if !config.WhatsAppEnabled {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "whatsapp disabled", "reason": "whatsapp_disabled"})
		return
	}

	if err := p.VerificationSender.ResetAuth(); err != nil {
		if errors.Is(err, whatsapp.ErrWhatsAppDisabled) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "whatsapp disabled", "reason": "whatsapp_disabled"})
			return
		}

		p.Logger.Warning("admin whatsapp reset failed: " + err.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	p.Logger.Info("admin whatsapp reset completed")
	c.JSON(http.StatusAccepted, schema.WhatsAppResetResponse{Status: "reset_requested"})
}

// internalWhatsAppVerifyHandler allows internal verification enqueue by trusted callers.
func internalWhatsAppVerifyHandler(p *platform.PABApi, c *gin.Context) {
	auth := c.GetHeader("Authorization")
	want := "Bearer " + config.WhatsAppInternalToken
	if config.WhatsAppInternalToken == "" || subtle.ConstantTimeCompare([]byte(auth), []byte(want)) != 1 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var payload schema.InternalWhatsAppVerify
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	payload.PhoneNumber = canonicalizePhoneNumber(payload.PhoneNumber)
	if !isValidCanonicalPhoneNumber(payload.PhoneNumber) {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	exists, err := p.Driver.PhoneNumberExists(c.Request.Context(), payload.PhoneNumber)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}
	if exists {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	if err := p.VerificationSender.Enqueue(payload.PhoneNumber); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}
