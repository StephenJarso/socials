package middleware

import (
	"context"
	"net/http"
	"social-network/internal/services" 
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

		// Validates string cookie and returns the clean models.Session struct
		session, err := m.AuthService.ValidateSession(cookie.Value)
		if err != nil {
			http.Error(w, "Unauthorized: Session is invalid or expired", http.StatusUnauthorized)
			return
		}

		// Inject the real user_id uuid.UUID object directly into the execution context
		ctx := context.WithValue(r.Context(), "user_id", session.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}