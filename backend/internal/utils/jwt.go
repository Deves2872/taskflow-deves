package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// var secret = "secret" // TODO: move to env later

func GenerateToken(userID, email string, secret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
