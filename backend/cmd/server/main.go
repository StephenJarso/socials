package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	// Registers the SQLite3 driver behind the scenes
	_ "github.com/mattn/go-sqlite3"

	// Core framework packages
	"social-network/backend/internal/middleware"
	"social-network/backend/pkg/db" // Adjust if your module path doesn't use 'backend/' prefix
)

func main() {
	log.Println("--- Launching Social Network Core Application ---")

	// 3. Opens or creates our local database file.
	sqliteConn, err := sql.Open("sqlite3", "./social_network.db")
	if err != nil {
		log.Fatalf("❌ BOOT ERROR: Could not open database connection: %v", err)
	}
	defer sqliteConn.Close()

	// 4. Calls your automated script to read SQL files and build tables BEFORE the server turns on
	if err := db.RunMigrations(sqliteConn); err != nil {
		log.Fatalf("❌ BOOT ERROR: Database migration pipeline failed: %v", err)
	}

	log.Println("🌐 System online! Database verification completely successful.")
}
