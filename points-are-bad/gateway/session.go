package gateway

import (
	"errors"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

const sessionUserKey = "sessionUser"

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

func extractToken(c *gin.Context) string {
	return c.Request.Header.Get("Authorization")
}

func SetSessionUser(c *gin.Context, user *schema.SessionUser) {
	copy := *user
	c.Set(sessionUserKey, &copy)
}

func GetSessionUser(c *gin.Context) (schema.SessionUser, bool) {
	val, exists := c.Get(sessionUserKey)
	if !exists {
		return schema.SessionUser{}, false
	}
	user, ok := val.(*schema.SessionUser)
	if !ok || user == nil {
		return schema.SessionUser{}, false
	}
	return *user, true
}

