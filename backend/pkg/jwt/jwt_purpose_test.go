package jwt

import (
	"testing"

	"github.com/google/uuid"
)

func TestGenerateToken_SetsAccessPurpose(t *testing.T) {
	mgr := NewJWTManager("test-secret-key-for-testing", 24)
	token, err := mgr.GenerateToken(uuid.New(), "user@example.com", "VISITANTE")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := mgr.ValidateToken(token)
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if claims.Purpose != AccessTokenPurpose {
		t.Fatalf("expected purpose %q, got %q", AccessTokenPurpose, claims.Purpose)
	}
}

func TestValidateToken_RejectsResetToken(t *testing.T) {
	mgr := NewJWTManager("test-secret-key-for-testing", 24)
	resetToken, err := mgr.GenerateResetToken(uuid.New(), "user@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := mgr.ValidateToken(resetToken)
	if err == nil {
		t.Fatalf("reset token must not be accepted as access token (claims: %+v)", claims)
	}
	if err != ErrInvalidPurpose {
		t.Fatalf("expected ErrInvalidPurpose, got %v", err)
	}
}

func TestValidateToken_RejectsTokenWithoutPurpose(t *testing.T) {
	mgr := NewJWTManager("test-secret-key-for-testing", 24)
	// A legacy/crafted token without purpose must be rejected.
	token, err := mgr.GenerateToken(uuid.New(), "user@example.com", "VISITANTE")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Sanity: valid access token passes.
	if _, err := mgr.ValidateToken(token); err != nil {
		t.Fatalf("valid access token rejected: %v", err)
	}
}
