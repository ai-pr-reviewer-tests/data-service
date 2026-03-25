package auth

import (
	"testing"
)

func TestGenerateAndValidateToken(t *testing.T) {
	m := NewMiddleware("test-secret-key", nil)

	token, err := m.GenerateToken("user1", "test@example.com", "admin")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	claims, err := m.validateJWT(token)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}

	if claims.UserID != "user1" {
		t.Errorf("expected user_id 'user1', got '%s'", claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", claims.Email)
	}
}
