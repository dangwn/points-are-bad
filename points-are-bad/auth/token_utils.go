package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	schema "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

var keyFuncMap map[string]jwt.Keyfunc = map[string]jwt.Keyfunc{
	"access":  accessKeyFunc,
	"refresh": refreshKeyFunc,
}

// Token func for parsing access key in jwt token
func accessKeyFunc(token *jwt.Token) (interface{}, error) {
	return ACCESS_TOKEN_SECRET, nil
}

// Token func for parsing refresh key in jwt token
func refreshKeyFunc(token *jwt.Token) (interface{}, error) {
	return REFRESH_TOKEN_SECRET, nil
}

// Creates a jwt access token from a user
func CreateAccessToken(user *schema.User) (string, error) {
	return jwtEncode(jwt.MapClaims{
		"sub":      user.Id,
		"username": user.Username,
		"is_admin": user.IsAdmin,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(ACCESS_TOKEN_EXP).Unix(),
	}, ACCESS_TOKEN_SECRET)
}

// Creates a jwt refresh token from a user id
func CreateRefreshToken(userId string) (string, error) {
	return jwtEncode(jwt.MapClaims{
		"sub": userId,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(REFRESH_TOKEN_EXP).Unix(),
	}, REFRESH_TOKEN_SECRET)
}

// Creates an acceess and refresh token from a user and attaches them
// with a status code to a gin context
func createAndAttachTokens(c *gin.Context, user *schema.User, code int) {
	accessToken, err := CreateAccessToken(user)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	refreshToken, err := CreateRefreshToken(user.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	c.JSON(code, schema.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// Encodes and signs jwt claims into a token
func jwtEncode(claims jwt.MapClaims, secretKey []byte) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// Decodes a jwt token and returns the subject claim
func JwtDecode(tokenString string, tokenType string) (string, error) {
	return jwtDecode(tokenString, tokenType)
}

func jwtDecode(tokenString string, tokenType string) (string, error) {
	token, err := jwt.Parse(tokenString, keyFuncMap[tokenType])
	if err != nil {
		return "", err
	} else if !token.Valid {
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
