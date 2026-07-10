package services

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// TestValidatePassword_TooShort verifies that weak passwords return length errors
func TestValidatePassword_TooShort(t *testing.T) {
	weakPassword := "123"
	issues := ValidatePassword(weakPassword)
	if len(issues) == 0 {
		t.Errorf("Validation Failed: expected issues for a short password, but got 0 complaints")
	}
}

// TestValidatePassword_Perfect verifies that strong passwords return no errors
func TestValidatePassword_Perfect(t *testing.T) {
	strongPassword := "SecurePass123"
	issues := ValidatePassword(strongPassword)
	if len(issues) != 0 {
		t.Errorf("Validation Failed: expected 0 issues for a strong password, but got %d issues: %v", len(issues), issues)
	}
}

// TestAuth_IntegrationWorkflow verifying registration and user lifecycle matching DB constraints
func TestAuth_IntegrationWorkflow(t *testing.T) {
	// 1. ARRANGE: Set up a temporary RAM database
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open RAM database: %v", err)
	}
	defer db.Close()

	// Exact schema matching migration file
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE COLLATE NOCASE,
			password_hash TEXT NOT NULL,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			nickname TEXT,
			date_of_birth TEXT NOT NULL,
			avatar_image_id TEXT,
			about_me TEXT,
			is_public INTEGER NOT NULL DEFAULT 1 CHECK (is_public IN (0,1)),
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now')),
			last_active_at TEXT,
			deleted_at TEXT
		);
	`)
	if err != nil {
		t.Fatalf("failed to construct users table schema: %v", err)
	}

	ctx := context.Background()
	dob, err := time.Parse("2006-01-02", "2000-01-01")
	if err != nil {
		t.Fatalf("failed to parse reference date: %v", err)
	}

	input := RegisterUserInput{
		Email:       "testuser@zone01.com",
		Password:    "SecurePassword123",
		FirstName:   "Ibrahim",
		LastName:    "Samwel",
		DateOfBirth: dob,
	}

	// 2. ACT: Perform registration side-effects against database
	user, err := RegisterUser(ctx, db, input)
	if err != nil {
		t.Fatalf("Registration failed on clean integration environment: %v", err)
	}

	if user.Email != input.Email {
		t.Errorf("Data Mismatch: Expected user email to be %s, got %s", input.Email, user.Email)
	}

	// 3. ACT & ASSERT: Verify Authentication/Login clears with valid password credentials
	_, err = AuthenticateUser(db, input.Email, "SecurePassword123")
	if err != nil {
		t.Errorf("Authentication failed for valid user credentials: %v", err)
	}

	// 4. ACT & ASSERT: Verify Authentication safely blocks invalid password attempts
	_, err = AuthenticateUser(db, input.Email, "WrongPassword")
	if err == nil {
		t.Errorf("Security Flaw: Access granted despite an invalid password token submission")
	}
}
