package middleware

import (
	"context"
	"net/http"
	"social-network/services"
)

type AuthMiddleware struct {
	AuthService *services.AuthService
}
func (m *AuthMiddleware) AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Error(w, "Unauthorized: Session cookie missing", http.StatusUnauthorized)
			return
		}