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

	// 1. Database Initialization & Verification
	sqliteConn, err := sql.Open("sqlite3", "./social_network.db")
	if err != nil {
		log.Fatalf("❌ BOOT ERROR: Could not open database connection: %v", err)
	}
	defer sqliteConn.Close()

	// Run migration pipeline BEFORE starting the server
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

	// TODO: Register upcoming feature handlers here as they get merged

	// 3. Wrap entire engine with your Global Error Handler Middleware
	protectedRoutes := middleware.GlobalErrorHandler(mux)

	// 4. Server configuration Parameters
	serverPort := ":8080"
	server := &http.Server{
		Addr:         serverPort,
		Handler:      protectedRoutes,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("🌐 System Online! Server spinning up on port %s...", serverPort)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("❌ FATAL: Server failed to start: %v", err)
	}
}