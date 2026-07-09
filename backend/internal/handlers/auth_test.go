package handlers

import (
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
