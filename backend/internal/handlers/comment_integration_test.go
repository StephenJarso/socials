package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/services"
	"backend/internal/websocket"

	"github.com/gofrs/uuid"
	_ "github.com/mattn/go-sqlite3"
)

type recordingCommentHub struct {
	messages []websocket.WebSocketMessage
}

func (h *recordingCommentHub) Publish(msg websocket.WebSocketMessage) {
	h.messages = append(h.messages, msg)
}

type commentIntegrationEnv struct {
	db      *sql.DB
	handler *CommentHandler
	hub     *recordingCommentHub
}

func setupCommentIntegrationTest(t *testing.T) *commentIntegrationEnv {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	execSQL(t, db, `
		CREATE TABLE users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			nickname TEXT,
			date_of_birth TEXT NOT NULL,
			avatar_image_id TEXT,
			cover_image_id TEXT,
			about_me TEXT,
			is_public INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			last_active_at TEXT,
			deleted_at TEXT
		);
	`)
	execSQL(t, db, `
		CREATE TABLE posts (
			id TEXT PRIMARY KEY,
			author_id TEXT NOT NULL,
			content TEXT NOT NULL,
			image_path TEXT,
			privacy_setting TEXT NOT NULL DEFAULT 'public',
			group_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME
		);
	`)
	execSQL(t, db, `
		CREATE TABLE comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			author_id TEXT NOT NULL,
			content TEXT NOT NULL,
			image_path TEXT,
			parent_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME
		);
	`)
	execSQL(t, db, `
		CREATE TABLE comment_reactions (
			user_id TEXT NOT NULL,
			comment_id TEXT NOT NULL,
			reaction_type TEXT NOT NULL CHECK (reaction_type IN ('like', 'dislike')),
			PRIMARY KEY (user_id, comment_id)
		);
	`)
	execSQL(t, db, `
		CREATE TABLE post_reactions (
			user_id TEXT NOT NULL,
			post_id TEXT NOT NULL,
			reaction_type TEXT NOT NULL CHECK (reaction_type IN ('like', 'dislike')),
			PRIMARY KEY (user_id, post_id)
		);
	`)
	execSQL(t, db, `
		CREATE TABLE groups (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT NOT NULL,
			creator_id TEXT NOT NULL
		);
	`)
	execSQL(t, db, `
		CREATE TABLE group_members (
			id TEXT PRIMARY KEY,
			group_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			role TEXT NOT NULL,
			UNIQUE (group_id, user_id)
		);
	`)

	commentRepo := repository.NewCommentRepository(db)
	reactionRepo := repository.NewReactionRepository(db)
	userRepo := services.NewUserService(db)
	postRepo := repository.NewPostRepository(db)
	hub := &recordingCommentHub{}
	commentService := services.NewCommentService(commentRepo, reactionRepo, userRepo, postRepo, hub)

	return &commentIntegrationEnv{
		db:      db,
		handler: NewCommentHandler(commentService, db),
		hub:     hub,
	}
}

func insertCommentUser(t *testing.T, db *sql.DB, id uuid.UUID, firstName, lastName string) {
	t.Helper()

	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO users (
			id, email, password_hash, first_name, last_name, date_of_birth,
			is_public, created_at, updated_at, last_active_at
		) VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, ?)
	`, id.String(), id.String()+"@example.com", "hash", firstName, lastName, "2000-01-01T00:00:00Z", now, now, now)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
}

func insertCommentPost(t *testing.T, db *sql.DB, id, authorID uuid.UUID, groupID *uuid.UUID) {
	t.Helper()

	var groupValue any
	if groupID != nil {
		groupValue = groupID.String()
	}

	_, err := db.Exec(`
		INSERT INTO posts (id, author_id, content, privacy_setting, group_id, created_at, updated_at)
		VALUES (?, ?, ?, 'public', ?, ?, ?)
	`, id.String(), authorID.String(), "post content", groupValue, time.Now().UTC(), time.Now().UTC())
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}
}

func performCommentRequest(t *testing.T, method, target, pathID string, userID uuid.UUID, body any, handler http.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()

	var requestBody bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&requestBody).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, target, &requestBody)
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", pathID)
	req = req.WithContext(context.WithValue(req.Context(), middleware.CtxUserID, userID.String()))

	rr := httptest.NewRecorder()
	handler(rr, req)
	return rr
}

func decodeCommentResponse(t *testing.T, rr *httptest.ResponseRecorder) models.CommentResponse {
	t.Helper()

	var response models.CommentResponse
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("decode comment response: %v", err)
	}
	return response
}

func TestAddAndGetCommentsIntegration(t *testing.T) {
	env := setupCommentIntegrationTest(t)

	authorID := uuid.Must(uuid.NewV4())
	postID := uuid.Must(uuid.NewV4())
	insertCommentUser(t, env.db, authorID, "Ada", "Lovelace")
	insertCommentPost(t, env.db, postID, authorID, nil)

	addRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), authorID, map[string]string{
		"content":   "First integration comment",
		"image_url": "/uploads/comment.png",
	}, env.handler.AddComment)
	if addRR.Code != http.StatusCreated {
		t.Fatalf("unexpected add status: %d, body: %s", addRR.Code, addRR.Body.String())
	}

	added := decodeCommentResponse(t, addRR)
	if added.Content != "First integration comment" {
		t.Fatalf("unexpected comment content: %q", added.Content)
	}
	if added.AuthorName != "Ada Lovelace" {
		t.Fatalf("unexpected author name: %q", added.AuthorName)
	}
	if added.ImageUrl != "/uploads/comment.png" {
		t.Fatalf("unexpected image url: %q", added.ImageUrl)
	}
	if len(env.hub.messages) != 1 || env.hub.messages[0].Type != "comment_created" {
		t.Fatalf("expected one comment_created websocket message, got %#v", env.hub.messages)
	}

	var storedContent string
	if err := env.db.QueryRow("SELECT content FROM comments WHERE id = ?", added.ID).Scan(&storedContent); err != nil {
		t.Fatalf("query stored comment: %v", err)
	}
	if storedContent != "First integration comment" {
		t.Fatalf("unexpected stored content: %q", storedContent)
	}

	getRR := performCommentRequest(t, http.MethodGet, "/api/posts/"+postID.String()+"/comments?limit=10", postID.String(), authorID, nil, env.handler.GetComments)
	if getRR.Code != http.StatusOK {
		t.Fatalf("unexpected get status: %d, body: %s", getRR.Code, getRR.Body.String())
	}

	var comments []models.CommentResponse
	if err := json.NewDecoder(getRR.Body).Decode(&comments); err != nil {
		t.Fatalf("decode comments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(comments))
	}
	if comments[0].ID != added.ID || comments[0].Content != added.Content {
		t.Fatalf("unexpected listed comment: %#v", comments[0])
	}
}
