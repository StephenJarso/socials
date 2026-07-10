package handlers

import (
    "database/sql"
    "testing"
    _ "github.com/mattn/go-sqlite3"

    "github.com/gofrs/uuid"
)

func execSQL(t *testing.T, db *sql.DB, s string) {
    if _, err := db.Exec(s); err != nil {
        t.Fatalf("exec sql failed: %v", err)
    }
}

func TestCreateEventIntegration(t *testing.T) {
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("open sqlite db: %v", err)
    }
    defer db.Close()

    execSQL(t, db, `CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, email TEXT);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS groups (id TEXT PRIMARY KEY, creator_id TEXT NOT NULL);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS group_members (id TEXT PRIMARY KEY, group_id TEXT NOT NULL, user_id TEXT NOT NULL, role TEXT NOT NULL);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS events (id TEXT PRIMARY KEY, group_id TEXT NOT NULL, title TEXT NOT NULL, description TEXT NOT NULL, date_time DATETIME NOT NULL, created_by TEXT NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS event_responses (id TEXT PRIMARY KEY, event_id TEXT NOT NULL, user_id TEXT NOT NULL, response TEXT NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP);`)
    execSQL(t, db, `CREATE TABLE IF NOT EXISTS notifications (id TEXT PRIMARY KEY, recipient_id TEXT NOT NULL, initiator_id TEXT, type TEXT NOT NULL, reference_id TEXT, message TEXT, is_read BOOLEAN DEFAULT FALSE, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`)

    userA := uuid.Must(uuid.NewV4())
    userB := uuid.Must(uuid.NewV4())

    execSQL(t, db, `INSERT INTO users (id, email) VALUES ('`+userA.String()+`', 'a@example.com')`)
    execSQL(t, db, `INSERT INTO users (id, email) VALUES ('`+userB.String()+`', 'b@example.com')`)

    groupID := uuid.Must(uuid.NewV4())
    execSQL(t, db, `INSERT INTO groups (id, creator_id) VALUES ('`+groupID.String()+`', '`+userA.String()+`')`)

    memberID := uuid.Must(uuid.NewV4())
    execSQL(t, db, `INSERT INTO group_members (id, group_id, user_id, role) VALUES ('`+memberID.String()+`', '`+groupID.String()+`', '`+userB.String()+`', 'member')`)
}
