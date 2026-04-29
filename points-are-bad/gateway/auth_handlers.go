package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/auth"
	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func loginHandler(p *platform.PABApi, c *gin.Context) {
	var loginUser schema.LoginUser
	if err := c.BindJSON(&loginUser); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	user, err := p.Driver.VerifyUserCredentials(loginUser.Email, loginUser.Password)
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

func logoutHandler(p *platform.PABApi, c *gin.Context) {
	DeleteRefreshToken(c)
	c.Status(http.StatusNoContent)
}

func refreshTokensHandler(p *platform.PABApi, c *gin.Context) {
	cookie, err := c.Request.Cookie(config.REFRESH_TOKEN_NAME)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	userId, err := auth.JwtDecode(cookie.Value, "refresh")
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	user, err := p.Driver.GetUserById(userId)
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

func sendVerificationEmailHandler(p *platform.PABApi, c *gin.Context) {
	var email schema.EmailAddress
	if err := c.BindJSON(&email); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if p.Driver.EmailExists(email.Email) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	payload := map[string]string{"email": email.Email}
	if err := p.Publisher.Send("email-verify", payload, map[string]interface{}{}); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}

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

	user, err := p.Driver.CreateUser(tokenUser.Username, email, tokenUser.Password)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.PopulatePredictionsByUserId(user.Id); err != nil {
		p.Driver.DeleteUserById(user.Id)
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

func deleteUserHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.DeleteUserById(currentUser.Id); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	DeleteRefreshToken(c)
	c.Status(http.StatusNoContent)
}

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

	if err := p.Driver.UpdateUsernameByUserId(currentUser.Id, username.Username); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}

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

	if err := p.Driver.UpdatePasswordByUserId(currentUser.Id, password.CurrentPassword, password.NewPassword); err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
}
