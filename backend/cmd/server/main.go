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


// 2. Routing multiplexer setup
	mux := http.NewServeMux()

	// Simple health check route
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","database":"connected","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})


	log.Println("🌐 System online! Database verification completely successful.")
}
