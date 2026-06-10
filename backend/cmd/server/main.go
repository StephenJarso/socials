package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	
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

	/// Run migration pipeline BEFORE starting the server
	if err := db.RunMigrations(sqliteConn); err != nil {
		log.Fatalf("❌ BOOT ERROR: Database migration pipeline failed: %v", err)
	}
	log.Println("💾 Database verification completely successful.")

	log.Println("🌐 System online! Database verification completely successful.")
}
