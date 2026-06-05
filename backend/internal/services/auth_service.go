package services

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"social-network/internal/models" 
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

// ValidateSession reads the session and parses it back into a real UUID model object
func (s *AuthService) ValidateSession(tokenStr string) (*models.Session, error) {
	// 1. Convert the browser's string cookie back into a strict uuid.UUID type
	parsedToken, err := uuid.Parse(tokenStr)
	if err != nil {
		return nil, errors.New("invalid session token format")
	}

	query := `SELECT id, user_id, expires_at, created_at FROM sessions WHERE id = ?`
	row := s.DB.QueryRow(query, parsedToken)

	var session models.Session
	err = row.Scan(&session.ID, &session.UserID, &session.ExpiresAt, &session.CreatedAt)
	if err != nil {
		return nil, err
	}

	// 2. Check if the token lifespan has run out
	if time.Now().After(session.ExpiresAt) {
		s.DeleteSession(tokenStr) // Automatically drop expired entries
		return nil, errors.New("session token has expired")
	}

	return &session, nil
}

// DeleteSession removes the active UUID session row from the system
func (s *AuthService) DeleteSession(tokenStr string) error {
	parsedToken, err := uuid.Parse(tokenStr)
	if err != nil {
		return errors.New("invalid session token format")
	}

	query := `DELETE FROM sessions WHERE id = ?`
	_, err = s.DB.Exec(query, parsedToken)
	return err
}