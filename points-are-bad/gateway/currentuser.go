package gateway

import (
	"errors"
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func decodeAccessToken(tokenString string) (*schema.SessionUser, error) {
	token, err := jwt.Parse(tokenString, func(*jwt.Token) (interface{}, error) {
		return config.AccessTokenSecret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("parsed JWT token is invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("error getting JWT token claims")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("error getting JWT sub claim")
	}

	isAdmin, ok := claims["is_admin"].(bool)
	if !ok {
		return nil, errors.New("error getting JWT admin claim")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return nil, errors.New("error getting JWT username claim")
	}

	return &schema.SessionUser{
		Id:       userID,
		IsAdmin:  isAdmin,
		Username: username,
	}, nil
}

// GetCurrentUser extracts the authenticated user from the Authorization header.
func GetCurrentUser(c *gin.Context) (*schema.SessionUser, error) {
	token := c.Request.Header.Get("Authorization")
	if token == "" {
		return nil, errors.New("no authorization header found")
	}
	return decodeAccessToken(token)
}

// IsCurrentUserAdmin returns true if the current request is from an admin user.
func IsCurrentUserAdmin(c *gin.Context) bool {
	user, err := GetCurrentUser(c)
	if err != nil {
		return false
	}
	return user.IsAdmin
}

func requireCurrentUserAdmin(c *gin.Context) bool {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}

	return true
}
