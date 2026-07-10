package services

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/websocket"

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

	// Stub out empty variables for remaining repository dependencies
	var reactionRepo repository.ReactionRepository
	var userRepo repository.UserRepository
	var imageRepo repository.ImageRepository
	var groupRepo repository.GroupRepository
	
	// Initialize a live, functional WebSocket Hub to prevent nil-pointer panics
	hub := websocket.NewHub()

	// Initialize our target post service engine with all 6 dependencies accounted for
	service := NewPostService(postRepo, reactionRepo, userRepo, imageRepo, groupRepo, hub)

	// Generate UUIDs using the team's gofrs package
	ownerID := uuid.Must(uuid.NewV4())
	strangerID := uuid.Must(uuid.NewV4())
	postID := uuid.Must(uuid.NewV4())

	// Plant a real post into the DB via the repo layer
	mockPost := &models.Post{
		ID:           postID,
		UserID:       ownerID,
		Content:      "Testing permissions on delete operations",
		PrivacyLevel: "public",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := postRepo.Create(context.Background(), mockPost); err != nil {
		t.Fatalf("failed to stage initial mock post: %v", err)
	}

	ctx := context.Background()

	// 2. ACT & ASSERT: Try to delete the post as a stranger (Expect failure)
	err = service.DeletePost(ctx, postID, strangerID)
	if err == nil {
		t.Errorf("Security Flaw: A stranger was permitted to delete someone else's post!")
	}

	// 3. ACT & ASSERT: Try to delete the post as the actual owner (Expect success)
	err = service.DeletePost(ctx, postID, ownerID)
	if err != nil {
		t.Errorf("Expected post owner to clear deletion permission checks, got: %v", err)
	}
}
