package gateway

import (
	"errors"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

var keyFuncMap = map[string]jwt.Keyfunc{
	"access":  func(*jwt.Token) (interface{}, error) { return config.AccessTokenSecret, nil },
	"refresh": func(*jwt.Token) (interface{}, error) { return config.RefreshTokenSecret, nil },
}

func CreateAccessToken(user *schema.User) (string, error) {
	return jwtEncode(jwt.MapClaims{
		"sub":      user.Id,
		"username": user.Username,
		"is_admin": user.IsAdmin,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(config.AccessTokenExp).Unix(),
	}, config.AccessTokenSecret)
}

func CreateRefreshToken(userID string) (string, error) {
	return jwtEncode(jwt.MapClaims{
		"sub": userID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(config.RefreshTokenExp).Unix(),
	}, config.RefreshTokenSecret)
}

func JwtDecode(tokenString, tokenType string) (string, error) {
	token, err := jwt.Parse(tokenString, keyFuncMap[tokenType])
	if err != nil {
		return "", err
	}
	if !token.Valid {
		return "", errors.New("parsed JWT token is invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("error getting JWT token claims")
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("error getting JWT token sub claim")
	}

	return sub, nil
}

func jwtEncode(claims jwt.MapClaims, secretKey []byte) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func DeleteRefreshToken(c *gin.Context) {
	c.SetCookie(config.RefreshTokenName, "", -1, "", config.TopLevelDomain, false, false)
}

func SetRefreshTokenCookie(c *gin.Context, token string) {
	c.SetCookie(config.RefreshTokenName, token, config.RefreshTokenMaxAge, "", config.TopLevelDomain, false, false)
}
