package services

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"backend/internal/models"
	"backend/internal/repository"

	"github.com/gofrs/uuid"
	_ "github.com/mattn/go-sqlite3"
)

func TestDeletePost_Permissions(t *testing.T) {
	// 1. ARRANGE: Set up a temporary RAM database
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open RAM database: %v", err)
	}
	defer db.Close()

	// Re-use the table schema the team established
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			author_id TEXT NOT NULL,
			content TEXT NOT NULL,
			image_path TEXT,
			privacy_setting TEXT NOT NULL DEFAULT 'public',
			group_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at TEXT
		);
	`)
	if err != nil {
		t.Fatalf("create posts table: %v", err)
	}

	// Instantiate the real repository using the SQLite memory db
	postRepo := repository.NewPostRepository(db)

	// Stub out empty variables for the other repos since we're only executing the deletion path
	var reactionRepo repository.ReactionRepository
	var userRepo repository.UserRepository
	var imageRepo repository.ImageRepository
	var groupRepo repository.GroupRepository
