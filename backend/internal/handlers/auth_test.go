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
