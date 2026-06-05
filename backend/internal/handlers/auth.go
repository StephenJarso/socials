package handlers

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"social-network/internal/services" 
	"social-network/internal/utils"    
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Mocking a User UUID for testing. In reality, this comes from your database after verifying credentials.
	mockUserUUID := uuid.New() 

	// 1. Generate the secure unique UUID token object
	tokenUUID := utils.GenerateSessionToken()

	// 2. Save the session to our database
	err := h.AuthService.CreateSession(mockUserUUID, tokenUUID, 24*time.Hour)
	if err != nil {
		http.Error(w, "Internal server error saving session", http.StatusInternalServerError)
		return
	}

	// 3. Send the session token down to the browser as a string text values
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    tokenUUID.String(), // Turn UUID to string here
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Path:     "/",
	})

	w.Write([]byte("Successfully logged in with secure UUID tracking!"))
}

func (h *AuthHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unauthorized: No session cookie found", http.StatusUnauthorized)
		return
	}

	// Drop record row using the text cookie string value
	h.AuthService.DeleteSession(cookie.Value)

	// Invalidate browser storage
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour),
		HttpOnly: true,
		Path:     "/",
	})

	w.Write([]byte("Successfully logged out!"))
}