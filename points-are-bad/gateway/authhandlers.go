package gateway

import (
	"net/http"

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

	user, err := p.Driver.VerifyUserCredentials(c.Request.Context(), loginUser.Email, loginUser.Password)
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
		c.AbortWithStatus(http.StatusBadRequest)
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

// sendVerificationEmailHandler sends a verification message to a user email.
// @Summary Send verification email
// @Tags auth
// @Accept json
// @Param email body schema.EmailAddress true "Email address"
// @Success 202 {string} string
// @Failure 400 {string} string
// @Failure 403 {string} string
// @Failure 500 {string} string
// @Router /auth/verify [post]
func sendVerificationEmailHandler(p *platform.PABApi, c *gin.Context) {
	var email schema.EmailAddress
	if err := c.BindJSON(&email); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	exists, err := p.Driver.EmailExists(c.Request.Context(), email.Email)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	if exists {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	if err := p.EmailVerifier.Enqueue(email.Email); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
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

	email, err := p.Redis.Get(tokenUser.Token)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	user, err := p.Driver.CreateUser(c.Request.Context(), tokenUser.Username, email, tokenUser.Password)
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
