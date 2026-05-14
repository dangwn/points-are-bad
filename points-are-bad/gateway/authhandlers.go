package gateway

import (
	"net/http"
	"strings"

	"github.com/dangwn/points-are-bad/points-are-bad/auth"
	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

// loginHandler authenticates a user and returns access and refresh tokens.
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body schema.LoginUser true "Login credentials"
// @Success 202 {object} schema.Token
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /auth/login [post]
func loginHandler(p *platform.PABApi, c *gin.Context) {
	var loginUser schema.LoginUser
	if err := c.BindJSON(&loginUser); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	username := strings.TrimSpace(loginUser.Username)
	if username == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	user, err := p.Driver.VerifyUserCredentials(c.Request.Context(), username, loginUser.Password)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	accessToken, err := auth.CreateAccessToken(user)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	refreshToken, err := auth.CreateRefreshToken(user.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	SetRefreshTokenCookie(c, refreshToken)
	c.JSON(http.StatusAccepted, schema.Token{
		AccessToken: accessToken,
		TokenType:   "Bearer",
	})
}

// logoutHandler clears the refresh token cookie.
// @Summary Logout user
// @Tags auth
// @Success 204 {string} string
// @Router /auth/logout [delete]
func logoutHandler(_ *platform.PABApi, c *gin.Context) {
	DeleteRefreshToken(c)
	c.Status(http.StatusNoContent)
}

// refreshTokensHandler issues a new access token from the refresh token cookie.
// @Summary Refresh tokens
// @Tags auth
// @Produce json
// @Success 202 {object} schema.Token
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /auth/refresh [post]
func refreshTokensHandler(p *platform.PABApi, c *gin.Context) {
	cookie, err := c.Request.Cookie(config.RefreshTokenName)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	userID, err := auth.JwtDecode(cookie.Value, "refresh")
	if err != nil {
		DeleteRefreshToken(c)
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	user, err := p.Driver.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	accessToken, err := auth.CreateAccessToken(user)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	refreshToken, err := auth.CreateRefreshToken(user.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	SetRefreshTokenCookie(c, refreshToken)
	c.JSON(http.StatusAccepted, schema.Token{
		AccessToken: accessToken,
		TokenType:   "Bearer",
	})
}

// sendVerificationMessageHandler sends a verification message to a user phone number.
// @Summary Send verification message
// @Tags auth
// @Accept json
// @Param phone_number body schema.PhoneNumber true "Phone number"
// @Success 202 {string} string
// @Failure 400 {string} string
// @Failure 403 {string} string
// @Failure 500 {string} string
// @Router /auth/verify [post]
func sendVerificationMessageHandler(p *platform.PABApi, c *gin.Context) {
	var payload schema.PhoneNumber
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}
	phoneNumber := canonicalizePhoneNumber(payload.PhoneNumber)
	if !isValidCanonicalPhoneNumber(phoneNumber) {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	exists, err := p.Driver.PhoneNumberExists(c.Request.Context(), phoneNumber)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	if exists {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	if err := p.VerificationSender.Enqueue(phoneNumber); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}

// checkVerificationTokenHandler checks if a verification token is valid.
// @Summary Check verification token
// @Tags auth
// @Produce json
// @Param token query string true "Verification token"
// @Success 200 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Router /auth/verify/check [get]
func checkVerificationTokenHandler(p *platform.PABApi, c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	_, err := p.Redis.Get(token)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	c.Status(http.StatusOK)
}

// createUserHandler creates a user using a verification token.
// @Summary Create user
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body schema.VerifyUser true "Verified user payload"
// @Success 201 {object} schema.Token
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 403 {string} string
// @Failure 500 {string} string
// @Router /auth/create [post]
func createUserHandler(p *platform.PABApi, c *gin.Context) {
	var tokenUser schema.VerifyUser
	if err := c.BindJSON(&tokenUser); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	phoneNumber, err := p.Redis.Get(tokenUser.Token)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}
	if !isValidCanonicalPhoneNumber(phoneNumber) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	user, err := p.Driver.CreateUser(c.Request.Context(), tokenUser.Username, phoneNumber, tokenUser.Password)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.PopulatePredictionsByUserID(c.Request.Context(), user.Id); err != nil {
		p.Driver.DeleteUserByID(c.Request.Context(), user.Id)
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	p.Redis.Del(tokenUser.Token)

	accessToken, err := auth.CreateAccessToken(user)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	refreshToken, err := auth.CreateRefreshToken(user.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	SetRefreshTokenCookie(c, refreshToken)
	c.JSON(http.StatusCreated, schema.Token{
		AccessToken: accessToken,
		TokenType:   "Bearer",
	})
}

func canonicalizePhoneNumber(phoneNumber string) string {
	var b strings.Builder
	b.Grow(len(phoneNumber))
	for _, r := range phoneNumber {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}

	return b.String()
}

func isValidCanonicalPhoneNumber(phoneNumber string) bool {
	if phoneNumber == "" || len(phoneNumber) > 32 {
		return false
	}

	for _, r := range phoneNumber {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}

// deleteUserHandler deletes the authenticated user.
// @Summary Delete current user
// @Tags auth
// @Security ApiKeyAuth
// @Success 204 {string} string
// @Failure 401 {string} string
// @Failure 403 {string} string
// @Router /auth/delete [delete]
func deleteUserHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.DeleteUserByID(c.Request.Context(), currentUser.Id); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	DeleteRefreshToken(c)
	c.Status(http.StatusNoContent)
}

// displayUserHandler returns user profile fields from the access token.
// @Summary Display current user
// @Tags auth
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} DisplayUserResponse
// @Failure 401 {string} string
// @Router /auth/display [get]
func displayUserHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username": currentUser.Username,
		"is_admin": currentUser.IsAdmin,
	})
}

// updateUsernameHandler updates the authenticated user's username.
// @Summary Update username
// @Tags auth
// @Security ApiKeyAuth
// @Accept json
// @Param payload body schema.Username true "Username payload"
// @Success 202 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 403 {string} string
// @Router /auth/update/username [put]
func updateUsernameHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	var username schema.Username
	if err := c.BindJSON(&username); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if username.Username == currentUser.Username {
		c.Status(http.StatusAccepted)
		return
	}

	usernameIsUnique, err := p.Driver.UsernameIsUnique(c.Request.Context(), username.Username)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}
	if !usernameIsUnique {
		c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
		return
	}

	if err := p.Driver.UpdateUsernameByUserID(c.Request.Context(), currentUser.Id, username.Username); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}

// updatePasswordHandler updates the authenticated user's password.
// @Summary Update password
// @Tags auth
// @Security ApiKeyAuth
// @Accept json
// @Param payload body schema.ComparePassword true "Password update payload"
// @Success 202 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 403 {string} string
// @Router /auth/update/password [put]
func updatePasswordHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	var password schema.ComparePassword
	if err := c.BindJSON(&password); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.UpdatePasswordByUserID(c.Request.Context(), currentUser.Id, password.CurrentPassword, password.NewPassword); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}
