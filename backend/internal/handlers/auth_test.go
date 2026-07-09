package handlers

import (
        "bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRegisterHandler_WrongMethod checks that non-POST requests are blocked
func TestRegisterHandler_WrongMethod(t *testing.T) {
	// 1. ARRANGE: Create a fake GET request (which is forbidden)
	req, err := http.NewRequest(http.MethodGet, "/api/auth/register", nil)
	if err != nil {
		t.Fatalf("Failed to create mock request: %v", err)
	}
// Create a recorder to capture the server's response
	rr := httptest.NewRecorder()

	// Initialize the real handler with a blank/nil database since we won't hit the DB anyway
	handler := RegisterHandler(nil)

	// 2. ACT: Fire the forbidden GET request into our handler
	handler.ServeHTTP(rr, req)

	// 3. ASSERT: Verify the guard slammed the door with a 405 Method Not Allowed
	expectedStatus := http.StatusMethodNotAllowed // This equals 405
	if rr.Code != expectedStatus {
		t.Errorf("Security Guard Failed: expected status %v, but got %v", expectedStatus, rr.Code)
	}
}
// TestRegisterHandler_InvalidJSON checks that bad JSON payloads are rejected
func TestRegisterHandler_InvalidJSON(t *testing.T) {
	// 1. ARRANGE: Create a POST request but pass broken gibberish instead of valid JSON
	brokenPayload := []byte(`{ name: ibrahim, missing_quotes_and_brackets `)
	
	req, err := http.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(brokenPayload))
	if err != nil {
		t.Fatalf("Failed to create mock request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := RegisterHandler(nil) // Still nil because it shouldn't reach the DB

	// 2. ACT: Send the broken text to the handler
	handler.ServeHTTP(rr, req)

	// 3. ASSERT: Expecting a 400 Bad Request
	expectedStatus := http.StatusBadRequest // This equals 400
	if rr.Code != expectedStatus {
		t.Errorf("Validation Failed: expected status %v for bad JSON, but got %v", expectedStatus, rr.Code)
	}
}
