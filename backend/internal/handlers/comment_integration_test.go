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

func TestCommentRepliesIntegration(t *testing.T) {
	env := setupCommentIntegrationTest(t)

	userID := uuid.Must(uuid.NewV4())
	postID := uuid.Must(uuid.NewV4())
	otherPostID := uuid.Must(uuid.NewV4())
	insertCommentUser(t, env.db, userID, "Grace", "Hopper")
	insertCommentPost(t, env.db, postID, userID, nil)
	insertCommentPost(t, env.db, otherPostID, userID, nil)

	parentRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), userID, map[string]string{
		"content": "Parent comment",
	}, env.handler.AddComment)
	if parentRR.Code != http.StatusCreated {
		t.Fatalf("unexpected parent status: %d, body: %s", parentRR.Code, parentRR.Body.String())
	}
	parent := decodeCommentResponse(t, parentRR)

	replyRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), userID, map[string]string{
		"content":   "Reply comment",
		"parent_id": parent.ID,
	}, env.handler.AddComment)
	if replyRR.Code != http.StatusCreated {
		t.Fatalf("unexpected reply status: %d, body: %s", replyRR.Code, replyRR.Body.String())
	}
	reply := decodeCommentResponse(t, replyRR)
	if reply.ParentID == nil || *reply.ParentID != parent.ID {
		t.Fatalf("expected reply parent_id %s, got %#v", parent.ID, reply.ParentID)
	}

	nestedReplyRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), userID, map[string]string{
		"content":   "Nested reply",
		"parent_id": reply.ID,
	}, env.handler.AddComment)
	if nestedReplyRR.Code != http.StatusBadRequest {
		t.Fatalf("expected nested reply to fail with 400, got %d: %s", nestedReplyRR.Code, nestedReplyRR.Body.String())
	}

	otherParentRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+otherPostID.String()+"/comments", otherPostID.String(), userID, map[string]string{
		"content": "Other parent",
	}, env.handler.AddComment)
	if otherParentRR.Code != http.StatusCreated {
		t.Fatalf("unexpected other parent status: %d, body: %s", otherParentRR.Code, otherParentRR.Body.String())
	}
	otherParent := decodeCommentResponse(t, otherParentRR)

	wrongPostReplyRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), userID, map[string]string{
		"content":   "Wrong post reply",
		"parent_id": otherParent.ID,
	}, env.handler.AddComment)
	if wrongPostReplyRR.Code != http.StatusBadRequest {
		t.Fatalf("expected cross-post reply to fail with 400, got %d: %s", wrongPostReplyRR.Code, wrongPostReplyRR.Body.String())
	}
}

func TestGroupPostCommentMembershipIntegration(t *testing.T) {
	env := setupCommentIntegrationTest(t)

	creatorID := uuid.Must(uuid.NewV4())
	memberID := uuid.Must(uuid.NewV4())
	outsiderID := uuid.Must(uuid.NewV4())
	groupID := uuid.Must(uuid.NewV4())
	postID := uuid.Must(uuid.NewV4())

	insertCommentUser(t, env.db, creatorID, "Group", "Creator")
	insertCommentUser(t, env.db, memberID, "Group", "Member")
	insertCommentUser(t, env.db, outsiderID, "Group", "Outsider")
	insertCommentPost(t, env.db, postID, creatorID, &groupID)

	_, err := env.db.Exec("INSERT INTO groups (id, title, description, creator_id) VALUES (?, ?, ?, ?)", groupID.String(), "Test group", "Group description", creatorID.String())
	if err != nil {
		t.Fatalf("insert group: %v", err)
	}
	_, err = env.db.Exec("INSERT INTO group_members (id, group_id, user_id, role) VALUES (?, ?, ?, ?)", uuid.Must(uuid.NewV4()).String(), groupID.String(), memberID.String(), "member")
	if err != nil {
		t.Fatalf("insert group member: %v", err)
	}

	outsiderAddRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), outsiderID, map[string]string{
		"content": "Outsider comment",
	}, env.handler.AddComment)
	if outsiderAddRR.Code != http.StatusForbidden {
		t.Fatalf("expected outsider add to fail with 403, got %d: %s", outsiderAddRR.Code, outsiderAddRR.Body.String())
	}

	memberAddRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), memberID, map[string]string{
		"content": "Member comment",
	}, env.handler.AddComment)
	if memberAddRR.Code != http.StatusCreated {
		t.Fatalf("expected member add to succeed, got %d: %s", memberAddRR.Code, memberAddRR.Body.String())
	}

	outsiderGetRR := performCommentRequest(t, http.MethodGet, "/api/posts/"+postID.String()+"/comments", postID.String(), outsiderID, nil, env.handler.GetComments)
	if outsiderGetRR.Code != http.StatusForbidden {
		t.Fatalf("expected outsider get to fail with 403, got %d: %s", outsiderGetRR.Code, outsiderGetRR.Body.String())
	}

	memberGetRR := performCommentRequest(t, http.MethodGet, "/api/posts/"+postID.String()+"/comments", postID.String(), memberID, nil, env.handler.GetComments)
	if memberGetRR.Code != http.StatusOK {
		t.Fatalf("expected member get to succeed, got %d: %s", memberGetRR.Code, memberGetRR.Body.String())
	}
}

func TestCommentReactionsIntegration(t *testing.T) {
	env := setupCommentIntegrationTest(t)

	authorID := uuid.Must(uuid.NewV4())
	reactorID := uuid.Must(uuid.NewV4())
	postID := uuid.Must(uuid.NewV4())
	insertCommentUser(t, env.db, authorID, "Katherine", "Johnson")
	insertCommentUser(t, env.db, reactorID, "Dorothy", "Vaughan")
	insertCommentPost(t, env.db, postID, authorID, nil)

	addCommentRR := performCommentRequest(t, http.MethodPost, "/api/posts/"+postID.String()+"/comments", postID.String(), authorID, map[string]string{
		"content": "Reaction target",
	}, env.handler.AddComment)
	if addCommentRR.Code != http.StatusCreated {
		t.Fatalf("unexpected add comment status: %d, body: %s", addCommentRR.Code, addCommentRR.Body.String())
	}
	comment := decodeCommentResponse(t, addCommentRR)

	likeRR := performCommentRequest(t, http.MethodPost, "/api/comments/"+comment.ID+"/reactions", comment.ID, reactorID, map[string]string{
		"reaction_type": "like",
	}, env.handler.AddCommentReaction)
	if likeRR.Code != http.StatusOK {
		t.Fatalf("expected like to succeed, got %d: %s", likeRR.Code, likeRR.Body.String())
	}

	likedGetRR := performCommentRequest(t, http.MethodGet, "/api/posts/"+postID.String()+"/comments", postID.String(), reactorID, nil, env.handler.GetComments)
	if likedGetRR.Code != http.StatusOK {
		t.Fatalf("unexpected get after like status: %d, body: %s", likedGetRR.Code, likedGetRR.Body.String())
	}
	var likedComments []models.CommentResponse
	if err := json.NewDecoder(likedGetRR.Body).Decode(&likedComments); err != nil {
		t.Fatalf("decode liked comments: %v", err)
	}
	if len(likedComments) != 1 || likedComments[0].LikesCount != 1 || likedComments[0].DislikesCount != 0 || likedComments[0].UserReaction != "like" {
		t.Fatalf("unexpected liked comment response: %#v", likedComments)
	}

	dislikeRR := performCommentRequest(t, http.MethodPost, "/api/comments/"+comment.ID+"/reactions", comment.ID, reactorID, map[string]string{
		"reaction_type": "dislike",
	}, env.handler.AddCommentReaction)
	if dislikeRR.Code != http.StatusOK {
		t.Fatalf("expected dislike update to succeed, got %d: %s", dislikeRR.Code, dislikeRR.Body.String())
	}

	dislikedGetRR := performCommentRequest(t, http.MethodGet, "/api/posts/"+postID.String()+"/comments", postID.String(), reactorID, nil, env.handler.GetComments)
	if dislikedGetRR.Code != http.StatusOK {
		t.Fatalf("unexpected get after dislike status: %d, body: %s", dislikedGetRR.Code, dislikedGetRR.Body.String())
	}
	var dislikedComments []models.CommentResponse
	if err := json.NewDecoder(dislikedGetRR.Body).Decode(&dislikedComments); err != nil {
		t.Fatalf("decode disliked comments: %v", err)
	}
	if len(dislikedComments) != 1 || dislikedComments[0].LikesCount != 0 || dislikedComments[0].DislikesCount != 1 || dislikedComments[0].UserReaction != "dislike" {
		t.Fatalf("unexpected disliked comment response: %#v", dislikedComments)
	}

	removeRR := performCommentRequest(t, http.MethodDelete, "/api/comments/"+comment.ID+"/reactions", comment.ID, reactorID, nil, env.handler.RemoveCommentReaction)
	if removeRR.Code != http.StatusNoContent {
		t.Fatalf("expected reaction delete to return 204, got %d: %s", removeRR.Code, removeRR.Body.String())
	}

	removedGetRR := performCommentRequest(t, http.MethodGet, "/api/posts/"+postID.String()+"/comments", postID.String(), reactorID, nil, env.handler.GetComments)
	if removedGetRR.Code != http.StatusOK {
		t.Fatalf("unexpected get after remove status: %d, body: %s", removedGetRR.Code, removedGetRR.Body.String())
	}
	var removedComments []models.CommentResponse
	if err := json.NewDecoder(removedGetRR.Body).Decode(&removedComments); err != nil {
		t.Fatalf("decode removed comments: %v", err)
	}
	if len(removedComments) != 1 || removedComments[0].LikesCount != 0 || removedComments[0].DislikesCount != 0 || removedComments[0].UserReaction != "" {
		t.Fatalf("unexpected removed reaction comment response: %#v", removedComments)
	}
}
