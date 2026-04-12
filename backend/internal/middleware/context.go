package middleware

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

// contextKey prevents collisions with other context keys
type contextKey string

const userKey contextKey = "user"

// GetUserID extracts user_id from JWT stored in request context
func GetUserID(r *http.Request) string {
	claims, ok := r.Context().Value(userKey).(jwt.MapClaims)
	if !ok {
		return ""
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return ""
	}

	return userID
}
