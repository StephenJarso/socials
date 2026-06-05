package handlers

import (
	"net/http"
	"time"
	
	"github.com/google/uuid"
	"social-network/services"
	"social-network/utils"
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