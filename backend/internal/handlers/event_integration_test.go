package handlers

import (
    "database/sql"
    "testing"
    _ "github.com/mattn/go-sqlite3"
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
}
