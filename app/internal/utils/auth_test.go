package utils_test

import (
	"testing"

	"app/internal/utils"
)

func TestPasswordHashing(t *testing.T) {
	password := "mypassword123"

	hash, err := utils.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Error("Expected non-empty hash string")
	}

	if !utils.CheckPasswordHash(password, hash) {
		t.Error("Expected password to match its hash")
	}

	if utils.CheckPasswordHash("wrongpassword", hash) {
		t.Error("Expected password check to fail for incorrect password")
	}
}

func TestJWTTokenLifecycle(t *testing.T) {
	userID := 42
	email := "user@example.com"

	token, err := utils.GenerateJWT(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	if token == "" {
		t.Error("Expected non-empty token string")
	}

	parsedUID, parsedEmail, err := utils.VerifyJWT(token)
	if err != nil {
		t.Fatalf("Failed to verify valid JWT: %v", err)
	}

	if parsedUID != userID || parsedEmail != email {
		t.Errorf("Mismatch in JWT claims. Got uid=%d, email=%s. Expected uid=%d, email=%s", parsedUID, parsedEmail, userID, email)
	}

	// Verify failure on corrupted token
	_, _, err = utils.VerifyJWT(token + "corrupt")
	if err == nil {
		t.Error("Expected error when verifying corrupted JWT token")
	}

	// Verify failure on empty token
	_, _, err = utils.VerifyJWT("")
	if err == nil {
		t.Error("Expected error when verifying empty JWT token")
	}
}
