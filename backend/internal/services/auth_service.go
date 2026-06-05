package services

import (
	"database/sql"
	"errors"
	"time"
	
	"github.com/google/uuid"
	"social-network/models"
)

type AuthService struct {
	DB *sql.DB
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{DB: db}
}

// CreateSession stores our strict UUID session model into SQLite
func (s *AuthService) CreateSession(userID uuid.UUID, token uuid.UUID, duration time.Duration) error {
	expiresAt := time.Now().Add(duration)
	createdAt := time.Now()

	query := `INSERT INTO sessions (id, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`
	_, err := s.DB.Exec(query, token, userID, expiresAt, createdAt)
	return err
}