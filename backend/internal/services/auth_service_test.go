package services

import (
	"testing"
)

// TestValidatePassword_TooShort verifies that weak passwords return length errors
func TestValidatePassword_TooShort(t *testing.T) {
	// 1. ARRANGE: Set up a password that breaks the length rule
	weakPassword := "123"

	// 2. ACT: Pass it directly into the service function
	issues := ValidatePassword(weakPassword)

	// 3. ASSERT: We expect issues to NOT be empty because "123" is too short
	if len(issues) == 0 {
		t.Errorf("Validation Failed: expected issues for a short password, but got 0 complaints")
	}
}
// TestValidatePassword_Perfect verifies that strong passwords return no errors
func TestValidatePassword_Perfect(t *testing.T) {
	// 1. ARRANGE: Set up a password that satisfies all criteria
	strongPassword := "SecurePass123"

	// 2. ACT: Pass it into the function
	issues := ValidatePassword(strongPassword)

	// 3. ASSERT: We expect 0 issues for a perfect password
	if len(issues) != 0 {
		t.Errorf("Validation Failed: expected 0 issues for a strong password, but got %d issues: %v", len(issues), issues)
	}
}

// TestAuth_Integration Workflow verifying registration and user lifecycle matching DB constraints
func TestAuth_IntegrationWorkflow(t *testing.T) {
	// 1. ARRANGE: Set up a temporary RAM database
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open RAM database: %v", err)
	}
	defer db.Close()

	// Build the schema structure required by the registration methods
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			first_name TEXT,
			last_name TEXT,
			date_of_birth TEXT,
			avatar_path TEXT,
			nickname TEXT,
			about_me TEXT,
			is_public INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		t.Fatalf("failed to construct users table schema: %v", err)
	}

	ctx := context.Background()
	input := RegisterUserInput{
		Email:       "testuser@zone01.com",
		Password:    "SecurePassword123",
		FirstName:   "Ibrahim",
		LastName:    "Samwel",
		DateOfBirth: "2000-01-01",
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
