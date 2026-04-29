package gateway

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func decodeAccessToken(tokenString string) (*schema.SessionUser, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return config.ACCESS_TOKEN_SECRET, nil
	})
	if err != nil {
		return nil, err
	} else if !token.Valid {
		return nil, errors.New("parsed JWT token is invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("error getting JWT token claims")
	}

	userId, ok := claims["sub"].(string)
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
		Id:       userId,
		IsAdmin:  isAdmin,
		Username: username,
	}, nil
}

func GetCurrentUser(c *gin.Context) (*schema.SessionUser, error) {
	token := c.Request.Header.Get("Authorization")
	if token == "" {
		return nil, errors.New("no authorization header found")
	}
	return decodeAccessToken(token)
}

func IsCurrentUserAdmin(c *gin.Context) bool {
	user, err := GetCurrentUser(c)
	if err != nil {
		return false
	}
	return user.IsAdmin
}
