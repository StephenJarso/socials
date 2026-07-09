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
