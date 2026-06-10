package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"runtime/debug"
	"social-network/backend/internal/errors" // Double-check your exact module name in go.mod
)

func GlobalErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[PANIC RECOVERY] %v\nStack Trace:\n%s", rec, debug.Stack())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(errors.Internal("An unexpected server error occurred", "Internal system panic intercepted"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func SendError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	if appErr, ok := err.(*errors.AppError); ok {
		w.WriteHeader(appErr.StatusCode)
		json.NewEncoder(w).Encode(appErr)
		return
	}
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(errors.Internal(err.Error(), "Uncategorized native application error"))
}
