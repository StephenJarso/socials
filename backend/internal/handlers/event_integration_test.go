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

    "backend/internal/repository"
    "backend/internal/services"
    "backend/internal/middleware"

    "github.com/gofrs/uuid"
    _ "github.com/mattn/go-sqlite3"
)

func execSQL(t *testing.T, db *sql.DB, s string) {
    if _, err := db.Exec(s); err != nil {
        t.Fatalf("exec sql failed: %v", err)
    }
}

// TestCreateEventIntegration verifies that creating an event by a group creator
// stores the event and returns the created event JSON.
func TestCreateEventIntegration(t *testing.T) {
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("open sqlite db: %v", err)
    }
    defer db.Close()

    // Minimal schema needed for the handler/service to operate
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, email TEXT);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS groups (id TEXT PRIMARY KEY, creator_id TEXT NOT NULL);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS group_members (id TEXT PRIMARY KEY, group_id TEXT NOT NULL, user_id TEXT NOT NULL, role TEXT NOT NULL);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS events (id TEXT PRIMARY KEY, group_id TEXT NOT NULL, title TEXT NOT NULL, description TEXT NOT NULL, date_time DATETIME NOT NULL, created_by TEXT NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS event_responses (id TEXT PRIMARY KEY, event_id TEXT NOT NULL, user_id TEXT NOT NULL, response TEXT NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS notifications (id TEXT PRIMARY KEY, recipient_id TEXT NOT NULL, initiator_id TEXT, type TEXT NOT NULL, reference_id TEXT, message TEXT, is_read BOOLEAN DEFAULT FALSE, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`)

    // Prepare test users and group
    userA := uuid.Must(uuid.NewV4())
    userB := uuid.Must(uuid.NewV4())

    execSQL(t, db, `INSERT INTO users (id, email) VALUES ('`+userA.String()+`', 'a@example.com')`)
    execSQL(t, db, `INSERT INTO users (id, email) VALUES ('`+userB.String()+`', 'b@example.com')`)

    groupID := uuid.Must(uuid.NewV4())
    execSQL(t, db, `INSERT INTO groups (id, creator_id) VALUES ('`+groupID.String()+`', '`+userA.String()+`')`)

    // Add userB as a member (so they should receive a notification)
    memberID := uuid.Must(uuid.NewV4())
    execSQL(t, db, `INSERT INTO group_members (id, group_id, user_id, role) VALUES ('`+memberID.String()+`', '`+groupID.String()+`', '`+userB.String()+`', 'member')`)

    // Initialize repositories and services
    eventRepo := repository.NewEventRepository(db)
    eventRespRepo := repository.NewEventResponseRepository(db)
    svc := services.NewEventService(eventRepo, eventRespRepo)

    handler := NewEventHandler(svc, db, nil)

    // Build request payload
    payload := map[string]string{
        "group_id":   groupID.String(),
        "title":      "Test Event",
        "description":"Integration test event",
        "date_time":  time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
    }
    b, _ := json.Marshal(payload)

    req, err := http.NewRequest(http.MethodPost, "/events", bytes.NewBuffer(b))
    if err != nil {
        t.Fatalf("failed to create request: %v", err)
    }
    req.Header.Set("Content-Type", "application/json")

    // Attach authenticated user (creator)
    ctx := context.WithValue(req.Context(), middleware.CtxUserID, userA.String())
    req = req.WithContext(ctx)

    rr := httptest.NewRecorder()
    handler.CreateEvent(rr, req)

    if rr.Code != http.StatusCreated {
        t.Fatalf("unexpected status code: %d, body: %s", rr.Code, rr.Body.String())
    }

    // Ensure an event was created
    var count int
    if err := db.QueryRow(`SELECT count(*) FROM events WHERE group_id = ?`, groupID.String()).Scan(&count); err != nil {
        t.Fatalf("count events failed: %v", err)
    }
    if count != 1 {
        t.Fatalf("expected 1 event, got %d", count)
    }

    // Ensure the handler returned the created event JSON with expected fields
    var resp map[string]any
    if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
        t.Fatalf("failed to decode response: %v", err)
    }
    if resp["title"] != "Test Event" {
        t.Fatalf("unexpected title in response: %v", resp["title"])
    }
    if resp["group_id"] != groupID.String() {
        t.Fatalf("unexpected group_id in response: %v", resp["group_id"])
    }
}
