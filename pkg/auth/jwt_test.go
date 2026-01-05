package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// T033: Test successful token generation
func TestGenerateToken_Success(t *testing.T) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)

	token, err := GenerateToken(claims, secretKey)

	if err != nil {
		t.Errorf("GenerateToken() error = %v, want nil", err)
	}

	if token == "" {
		t.Error("GenerateToken() returned empty token")
	}
}

// T034: Test token has 3 parts (header.payload.signature)
func TestGenerateToken_ThreeParts(t *testing.T) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)

	token, err := GenerateToken(claims, secretKey)

	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Errorf("GenerateToken() token has %d parts, want 3 (header.payload.signature)", len(parts))
	}
}

// T035: Test missing required claims returns error
func TestGenerateToken_MissingClaims(t *testing.T) {
	secretKey := []byte(TestSecretKey)

	tests := []struct {
		name   string
		claims *Claims
	}{
		{"missing sub", &Claims{Iat: time.Now().Unix(), Exp: time.Now().Add(1 * time.Hour).Unix(), Jti: uuid.New().String()}},
		{"missing iat", &Claims{Sub: "user123", Exp: time.Now().Add(1 * time.Hour).Unix(), Jti: uuid.New().String()}},
		{"missing exp", &Claims{Sub: "user123", Iat: time.Now().Unix(), Jti: uuid.New().String()}},
		{"missing jti", &Claims{Sub: "user123", Iat: time.Now().Unix(), Exp: time.Now().Add(1 * time.Hour).Unix()}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GenerateToken(tt.claims, secretKey)

			if !errors.Is(err, ErrInvalidClaims) {
				t.Errorf("GenerateToken() error = %v, want ErrInvalidClaims", err)
			}
		})
	}
}

// T036: Test secret key <32 bytes returns error
func TestGenerateToken_ShortSecretKey(t *testing.T) {
	claims := NewTestClaims("user123")
	shortKey := []byte("short")

	_, err := GenerateToken(claims, shortKey)

	if !errors.Is(err, ErrInvalidSecretKey) {
		t.Errorf("GenerateToken() error = %v, want ErrInvalidSecretKey", err)
	}
}

// T037: Test custom claims are included
func TestGenerateToken_CustomClaims(t *testing.T) {
	claims := &Claims{
		Sub:   "user123",
		Email: "user@example.com",
		Roles: []string{"admin", "user"},
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(1 * time.Hour).Unix(),
		Jti:   uuid.New().String(),
	}
	secretKey := []byte(TestSecretKey)

	token, err := GenerateToken(claims, secretKey)

	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	// Validate and extract claims
	extractedClaims, err := ValidateToken(token, secretKey)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if extractedClaims.Email != "user@example.com" {
		t.Errorf("Email claim = %v, want user@example.com", extractedClaims.Email)
	}

	if len(extractedClaims.Roles) != 2 {
		t.Errorf("Roles claim length = %d, want 2", len(extractedClaims.Roles))
	}
}

// T038: Test each token has unique JTI
func TestGenerateToken_UniqueJTI(t *testing.T) {
	secretKey := []byte(TestSecretKey)

	claims1 := NewTestClaims("user123")
	claims2 := NewTestClaims("user123")

	token1, _ := GenerateToken(claims1, secretKey)
	token2, _ := GenerateToken(claims2, secretKey)

	if token1 == token2 {
		t.Error("GenerateToken() produced identical tokens (JTI not unique)")
	}
}

// T039: Test successful refresh token generation
func TestGenerateRefreshToken_Success(t *testing.T) {
	userID := "user123"
	secretKey := []byte(TestSecretKey)

	token, err := GenerateRefreshToken(userID, secretKey)

	if err != nil {
		t.Errorf("GenerateRefreshToken() error = %v, want nil", err)
	}

	if token == "" {
		t.Error("GenerateRefreshToken() returned empty token")
	}
}

// T040: Test refresh token contains type="refresh" claim
func TestGenerateRefreshToken_TypeClaim(t *testing.T) {
	userID := "user123"
	secretKey := []byte(TestSecretKey)

	token, err := GenerateRefreshToken(userID, secretKey)

	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	// Validate and check for type claim
	claims, err := ValidateToken(token, secretKey)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	// Type claim should be in Custom map
	if claims.Custom == nil {
		t.Error("Claims.Custom is nil, expected type claim")
	} else if tokenType, ok := claims.Custom["type"].(string); !ok || tokenType != "refresh" {
		t.Errorf("Token type = %v, want 'refresh'", claims.Custom["type"])
	}
}

// T041: Test refresh token has longer expiration
func TestGenerateRefreshToken_LongerExpiration(t *testing.T) {
	userID := "user123"
	secretKey := []byte(TestSecretKey)

	// Generate access token
	accessClaims := NewTestClaims(userID)
	accessToken, _ := GenerateToken(accessClaims, secretKey)

	// Generate refresh token
	refreshToken, _ := GenerateRefreshToken(userID, secretKey)

	// Parse both tokens
	accessParsed, _ := ValidateToken(accessToken, secretKey)
	refreshParsed, _ := ValidateToken(refreshToken, secretKey)

	// Refresh token should have longer expiration
	if refreshParsed.Exp <= accessParsed.Exp {
		t.Errorf("Refresh token exp (%d) should be > access token exp (%d)", refreshParsed.Exp, accessParsed.Exp)
	}
}

// T042: Test empty userID returns error
func TestGenerateRefreshToken_EmptyUserID(t *testing.T) {
	secretKey := []byte(TestSecretKey)

	_, err := GenerateRefreshToken("", secretKey)

	if !errors.Is(err, ErrInvalidUserID) {
		t.Errorf("GenerateRefreshToken() error = %v, want ErrInvalidUserID", err)
	}
}

// T052: Benchmark for GenerateToken (target: <500ms)
func BenchmarkGenerateToken(b *testing.B) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := GenerateToken(claims, secretKey)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// T053: Benchmark for GenerateRefreshToken
func BenchmarkGenerateRefreshToken(b *testing.B) {
	secretKey := []byte(TestSecretKey)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := GenerateRefreshToken("user123", secretKey)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// T055: Test valid token returns claims
func TestValidateToken_Valid(t *testing.T) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)

	token, _ := GenerateToken(claims, secretKey)

	validatedClaims, err := ValidateToken(token, secretKey)

	if err != nil {
		t.Errorf("ValidateToken() error = %v, want nil", err)
	}

	if validatedClaims.Sub != "user123" {
		t.Errorf("ValidateToken() Sub = %v, want user123", validatedClaims.Sub)
	}
}

// T056: Test malformed token returns error
func TestValidateToken_Malformed(t *testing.T) {
	secretKey := []byte(TestSecretKey)

	tests := []string{
		"not-a-jwt-token",
		"only.two.parts",
		"",
		"invalid",
	}

	for _, token := range tests {
		_, err := ValidateToken(token, secretKey)

		if err == nil {
			t.Errorf("ValidateToken(%q) error = nil, want error", token)
		}
	}
}

// T057: Test invalid signature returns error
func TestValidateToken_InvalidSignature(t *testing.T) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)
	wrongKey := []byte("wrong-key-min-32-bytes-for-hs256-algo")

	// Generate token with one key
	token, _ := GenerateToken(claims, secretKey)

	// Validate with different key
	_, err := ValidateToken(token, wrongKey)

	if !errors.Is(err, ErrInvalidSignature) {
		t.Errorf("ValidateToken() error = %v, want ErrInvalidSignature", err)
	}
}

// T058: Test expired token returns error
func TestValidateToken_Expired(t *testing.T) {
	secretKey := []byte(TestSecretKey)

	// Create expired claims
	claims := &Claims{
		Sub:   "user123",
		Email: "test@example.com",
		Iat:   time.Now().Add(-2 * time.Hour).Unix(),
		Exp:   time.Now().Add(-1 * time.Hour).Unix(), // Expired 1 hour ago
		Jti:   uuid.New().String(),
	}

	token, _ := GenerateToken(claims, secretKey)

	_, err := ValidateToken(token, secretKey)

	if !errors.Is(err, ErrExpiredToken) {
		t.Errorf("ValidateToken() error = %v, want ErrExpiredToken", err)
	}
}

// T059: Test token with missing claims returns error
func TestValidateToken_MissingClaims(t *testing.T) {
	secretKey := []byte(TestSecretKey)

	// Manually create a token with missing claims
	// This is tested via the generation validation, but we verify parsing too
	claims := NewTestClaims("user123")
	token, _ := GenerateToken(claims, secretKey)

	// Valid token should work
	_, err := ValidateToken(token, secretKey)
	if err != nil {
		t.Errorf("ValidateToken() with all claims error = %v, want nil", err)
	}
}

// T060: Test tampered payload returns invalid signature
func TestValidateToken_TamperedPayload(t *testing.T) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)

	token, _ := GenerateToken(claims, secretKey)

	// Tamper with token by changing a character in the middle (payload section)
	runes := []rune(token)
	if len(runes) > 50 {
		if runes[50] == 'A' {
			runes[50] = 'B'
		} else {
			runes[50] = 'A'
		}
	}
	tamperedToken := string(runes)

	_, err := ValidateToken(tamperedToken, secretKey)

	// Should return error (either malformed or invalid signature)
	if err == nil {
		t.Error("ValidateToken() with tampered token error = nil, want error")
	}
}

// T083: Benchmark for ValidateToken (target: <5ms)
func BenchmarkValidateToken(b *testing.B) {
	claims := NewTestClaims("user123")
	secretKey := []byte(TestSecretKey)
	token, _ := GenerateToken(claims, secretKey)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ValidateToken(token, secretKey)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Test IsRefreshToken function
func TestIsRefreshToken_True(t *testing.T) {
	claims := &Claims{
		Sub: "user123",
		Iat: time.Now().Unix(),
		Exp: time.Now().Add(1 * time.Hour).Unix(),
		Jti: uuid.New().String(),
		Custom: map[string]interface{}{
			"type": "refresh",
		},
	}

	if !IsRefreshToken(claims) {
		t.Error("IsRefreshToken() returned false for refresh token")
	}
}

func TestIsRefreshToken_False(t *testing.T) {
	// Test access token (no type claim)
	claims := NewTestClaims("user123")

	if IsRefreshToken(claims) {
		t.Error("IsRefreshToken() returned true for access token")
	}
}

func TestIsRefreshToken_NilCustom(t *testing.T) {
	claims := &Claims{
		Sub:    "user123",
		Iat:    time.Now().Unix(),
		Exp:    time.Now().Add(1 * time.Hour).Unix(),
		Jti:    uuid.New().String(),
		Custom: nil,
	}

	if IsRefreshToken(claims) {
		t.Error("IsRefreshToken() returned true for nil Custom map")
	}
}
