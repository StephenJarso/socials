package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	// Fixed Paths: Added 'internal' to match your directory tree
	"social-network/internal/handlers"
	"social-network/internal/middleware"
	"social-network/internal/services"
	"social-network/pkg/db"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	log.Println("--- Launching Social Network Core Application ---")

	sqliteConn, err := sql.Open("sqlite3", "./social_network.db")
	if err != nil {
		log.Fatalf("❌ BOOT ERROR: Could not open database connection: %v", err)
	}
	defer sqliteConn.Close()

	if err := db.RunMigrations(sqliteConn); err != nil {
		log.Fatalf("❌ BOOT ERROR: Database migration pipeline failed: %v", err)
	}

	authService := services.NewAuthService(sqliteConn)
	authHandler := &handlers.AuthHandler{AuthService: authService}
	authMiddleware := &middleware.AuthMiddleware{AuthService: authService}

	http.HandleFunc("/login", authHandler.LoginHandler)
	http.HandleFunc("/logout", authHandler.LogoutHandler)

	http.HandleFunc("/dashboard", authMiddleware.AuthRequired(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		fmt.Fprintf(w, "🔑 Welcome to the secure dashboard! Your authenticated User UUID is: %v\n", userID)
	}))

	log.Println("🌐 System online! Sandbox environment listening on http://localhost:8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("❌ SERVER CRASH: %v", err)
	}
}