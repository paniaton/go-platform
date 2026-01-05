package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Test fixtures for Claims struct

// NewTestClaims creates a Claims instance with test data for use in tests.
// It generates a unique JTI for each call to prevent token replay in tests.
func NewTestClaims(userID string) *Claims {
	return &Claims{
		Sub:   userID,
		Email: "test@example.com",
		Roles: []string{"user"},
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}
}

// TestSecretKey is a test secret key for JWT signing.
// NEVER use this in production - it's only for testing.
const TestSecretKey = "test-secret-key-min-32-bytes-long-for-hs256-algorithm"

// TestPassword is a test password that meets strength requirements
const TestPassword = "TestP@ssw0rd123"

// TestPasswordHash is the bcrypt hash of TestPassword for testing validation
// Generated with cost factor 12
const TestPasswordHash = "$2a$12$R9h/cIPz0gi.URNNX3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jWMUW"

// TestClaims provides a reusable test claims instance
var TestClaims = &Claims{
	Sub:   "test-user-123",
	Email: "test@example.com",
	Roles: []string{"user", "tester"},
	Iat:   time.Now().Unix(),
	Exp:   time.Now().Add(15 * time.Minute).Unix(),
	Jti:   "test-jti-" + uuid.New().String(),
}

func TestGetClaimsFromContext(t *testing.T) {
	claims := NewTestClaims("user123")
	ctx := setClaims(context.Background(), claims)

	retrieved, err := GetClaims(ctx)
	if err != nil {
		t.Errorf("GetClaims() error = %v, want nil", err)
	}

	if retrieved.Sub != "user123" {
		t.Errorf("GetClaims() Sub = %v, want user123", retrieved.Sub)
	}

	if retrieved.Email != "test@example.com" {
		t.Errorf("GetClaims() Email = %v, want test@example.com", retrieved.Email)
	}
}

func TestGetClaimsFromEmptyContext(t *testing.T) {
	ctx := context.Background()

	_, err := GetClaims(ctx)
	if err != ErrClaimsNotFound {
		t.Errorf("GetClaims() error = %v, want ErrClaimsNotFound", err)
	}
}

func TestSetAndGetClaims(t *testing.T) {
	claims := &Claims{
		Sub:   "user456",
		Email: "user@example.com",
		Roles: []string{"admin", "user"},
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(1 * time.Hour).Unix(),
		Jti:   uuid.New().String(),
	}

	ctx := setClaims(context.Background(), claims)
	retrieved, err := GetClaims(ctx)

	if err != nil {
		t.Errorf("GetClaims() error = %v, want nil", err)
	}

	if retrieved.Sub != claims.Sub {
		t.Errorf("GetClaims() Sub = %v, want %v", retrieved.Sub, claims.Sub)
	}

	if len(retrieved.Roles) != 2 {
		t.Errorf("GetClaims() Roles length = %v, want 2", len(retrieved.Roles))
	}
}
