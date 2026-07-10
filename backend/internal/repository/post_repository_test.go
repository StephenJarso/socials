package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"backend/internal/models"

	"github.com/gofrs/uuid"
	_ "github.com/mattn/go-sqlite3"
)

func TestGetFeedPostsPrivacy(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	defer db.Close()

	// Create tables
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

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS post_recipients (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		t.Fatalf("create post_recipients table: %v", err)
	}

	repo := NewPostRepository(db)

	userA := uuid.Must(uuid.NewV4())
	userB := uuid.Must(uuid.NewV4())
	userC := uuid.Must(uuid.NewV4())

	ctx := context.Background()

	// 1. Create a public post by user A
	publicPostA := &models.Post{
		ID:           uuid.Must(uuid.NewV4()),
		UserID:       userA,
		Content:      "Public post from A",
		PrivacyLevel: "public",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := repo.Create(ctx, publicPostA); err != nil {
		t.Fatalf("failed to create publicPostA: %v", err)
	}

	// 2. Create an almost_private post by user A
	almostPrivatePostA := &models.Post{
		ID:           uuid.Must(uuid.NewV4()),
		UserID:       userA,
		Content:      "Almost private post from A",
		PrivacyLevel: "almost_private",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := repo.Create(ctx, almostPrivatePostA); err != nil {
		t.Fatalf("failed to create almostPrivatePostA: %v", err)
	}

	// 3. Create a private post by user A with user B as recipient
	privatePostA := &models.Post{
		ID:           uuid.Must(uuid.NewV4()),
		UserID:       userA,
		Content:      "Private post from A to B",
		PrivacyLevel: "private",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := repo.Create(ctx, privatePostA); err != nil {
		t.Fatalf("failed to create privatePostA: %v", err)
	}
	err = repo.AddRecipient(ctx, &models.PostRecipient{
		ID:        uuid.Must(uuid.NewV4()),
		PostID:    privatePostA.ID,
		UserID:    userB,
		CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("failed to add recipient B to privatePostA: %v", err)
	}

	// Test Case 1: User B's feed (where B does NOT follow A, but B is a recipient of B's private post, and B should see A's public post)
	// userIDs passed to GetFeedPosts will only contain User B's own ID
	feedB, err := repo.GetFeedPosts(ctx, userB, []uuid.UUID{userB}, 10, 0)
	if err != nil {
		t.Fatalf("failed to get User B's feed: %v", err)
	}

	// B should see A's public post (regardless of follow), and the private post where B is a recipient.
	// B should NOT see A's almost_private post.
	var seenPublic, seenPrivate, seenAlmostPrivate bool
	for _, p := range feedB {
		if p.ID == publicPostA.ID {
			seenPublic = true
		}
		if p.ID == privatePostA.ID {
			seenPrivate = true
		}
		if p.ID == almostPrivatePostA.ID {
			seenAlmostPrivate = true
		}
	}

	if !seenPublic {
		t.Errorf("Expected User B to see User A's public post, but it was missing from feed")
	}
	if !seenPrivate {
		t.Errorf("Expected User B to see User A's private post (as B is a recipient), but it was missing")
	}
	if seenAlmostPrivate {
		t.Errorf("Did not expect User B to see User A's almost_private post since B does not follow A")
	}

	// Test Case 2: User C's feed (where C does NOT follow A, and is NOT a recipient)
	feedC, err := repo.GetFeedPosts(ctx, userC, []uuid.UUID{userC}, 10, 0)
	if err != nil {
		t.Fatalf("failed to get User C's feed: %v", err)
	}

	// C should see A's public post (regardless of follow), but NOT see private or almost_private posts
	seenPublic = false
	seenPrivate = false
	seenAlmostPrivate = false
	for _, p := range feedC {
		if p.ID == publicPostA.ID {
			seenPublic = true
		}
		if p.ID == privatePostA.ID {
			seenPrivate = true
		}
		if p.ID == almostPrivatePostA.ID {
			seenAlmostPrivate = true
		}
	}

	if !seenPublic {
		t.Errorf("Expected User C to see User A's public post, but it was missing from feed")
	}
	if seenPrivate {
		t.Errorf("Did not expect User C to see User A's private post")
	}
	if seenAlmostPrivate {
		t.Errorf("Did not expect User C to see User A's almost_private post")
	}

	// Test Case 3: User B's feed (where B follows A, so A's ID is in B's userIDs list)
	feedBFollows, err := repo.GetFeedPosts(ctx, userB, []uuid.UUID{userB, userA}, 10, 0)
	if err != nil {
		t.Fatalf("failed to get User B's feed when following: %v", err)
	}

	// B should see A's public, almost_private (since B follows A), and private (as recipient) posts.
	seenPublic = false
	seenPrivate = false
	seenAlmostPrivate = false
	for _, p := range feedBFollows {
		if p.ID == publicPostA.ID {
			seenPublic = true
		}
		if p.ID == privatePostA.ID {
			seenPrivate = true
		}
		if p.ID == almostPrivatePostA.ID {
			seenAlmostPrivate = true
		}
	}

	if !seenPublic {
		t.Errorf("Expected User B to see User A's public post when following")
	}
	if !seenPrivate {
		t.Errorf("Expected User B to see User A's private post when following")
	}
	if !seenAlmostPrivate {
		t.Errorf("Expected User B to see User A's almost_private post when following")
	}
}
