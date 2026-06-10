package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"runtime/debug"
	"social-network/errors" 
)
// GlobalErrorHandler catches application panics and logs them safely
func GlobalErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// Log the stack trace locally in your terminal for debugging
				log.Printf("[PANIC RECOVERY] %v\nStack Trace:\n%s", rec, debug.Stack())

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(errors.Internal("An unexpected server error occurred", "Internal system panic intercepted"))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
