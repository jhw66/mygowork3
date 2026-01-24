package utils

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var JWTsecret = []byte("wjh666")

type MyClaims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"user_name"`
	jwt.RegisteredClaims
}

// 签发token
func GenerateToken(userID int, username string, Password string) (string, error) {
	claims := MyClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(20 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "todo_list",
			Subject:   strconv.Itoa(userID),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTsecret)
}

// 验证token
func ParseToken(tokenStr string) (*MyClaims, error) {
	parts := strings.SplitN(tokenStr, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, errors.New("invalid token format")
	}
	token, err := jwt.ParseWithClaims(parts[1], &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return JWTsecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*MyClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
