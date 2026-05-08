package auth

import (
	"errors"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/golang-jwt/jwt"
)

var keyFuncMap = map[string]jwt.Keyfunc{
	"access":  func(*jwt.Token) (interface{}, error) { return config.AccessTokenSecret, nil },
	"refresh": func(*jwt.Token) (interface{}, error) { return config.RefreshTokenSecret, nil },
}

// CreateAccessToken returns a signed JWT access token for the given user.
func CreateAccessToken(user *schema.User) (string, error) {
	return jwtEncode(jwt.MapClaims{
		"sub":      user.Id,
		"username": user.Username,
		"is_admin": user.IsAdmin,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(config.AccessTokenExp).Unix(),
	}, config.AccessTokenSecret)
}

// CreateRefreshToken returns a signed JWT refresh token for the given user ID.
func CreateRefreshToken(userID string) (string, error) {
	return jwtEncode(jwt.MapClaims{
		"sub": userID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(config.RefreshTokenExp).Unix(),
	}, config.RefreshTokenSecret)
}

// JwtDecode parses a JWT token string and returns the subject claim.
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
