package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yourorg/go-platform/pkg/auth"
)

var testSecretKey = []byte("test-secret-key-min-32-bytes-long-for-hs256-algorithm")

// T063: Test request with valid token proceeds to handler
func TestJWTMiddleware_ValidToken(t *testing.T) {
	// Create test claims and token
	claims := &auth.Claims{
		Sub:   "user123",
		Email: "test@example.com",
		Roles: []string{"user"},
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	token, err := auth.GenerateToken(claims, testSecretKey)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	// Create test handler
	handlerCalled := false
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true

		// Verify claims are in context
		extractedClaims, err := auth.GetClaims(r.Context())
		if err != nil {
			t.Errorf("GetClaims() error = %v, want nil", err)
		}

		if extractedClaims.Sub != "user123" {
			t.Errorf("Claims.Sub = %v, want user123", extractedClaims.Sub)
		}

		w.WriteHeader(http.StatusOK)
	})

	// Wrap handler with middleware
	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	// Create request with valid token
	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	// Execute request
	handler.ServeHTTP(w, req)

	// Verify handler was called
	if !handlerCalled {
		t.Error("Handler was not called with valid token")
	}

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("Response code = %d, want %d", w.Code, http.StatusOK)
	}
}

// T064: Test request without Authorization header returns 401
func TestJWTMiddleware_MissingHeader(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called without Authorization header")
	})

	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	req := httptest.NewRequest("GET", "/protected", nil)
	// No Authorization header set
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Response code = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	body := w.Body.String()
	if body != "missing authorization token\n" {
		t.Errorf("Response body = %q, want 'missing authorization token\\n'", body)
	}
}

// T065: Test request with expired token returns 401
func TestJWTMiddleware_ExpiredToken(t *testing.T) {
	// Create expired claims
	claims := &auth.Claims{
		Sub:   "user123",
		Email: "test@example.com",
		Iat:   time.Now().Add(-2 * time.Hour).Unix(),
		Exp:   time.Now().Add(-1 * time.Hour).Unix(), // Expired
		Jti:   uuid.New().String(),
	}

	token, err := auth.GenerateToken(claims, testSecretKey)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called with expired token")
	})

	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Response code = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	body := w.Body.String()
	if body != "token has expired\n" {
		t.Errorf("Response body = %q, want 'token has expired\\n'", body)
	}
}

// T066: Test request with invalid signature returns 401
func TestJWTMiddleware_InvalidSignature(t *testing.T) {
	// Generate token with different secret
	wrongKey := []byte("wrong-secret-key-min-32-bytes-for-hs256")
	claims := &auth.Claims{
		Sub:   "user123",
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	token, err := auth.GenerateToken(claims, wrongKey)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called with invalid signature")
	})

	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Response code = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	body := w.Body.String()
	if body != "invalid token signature\n" {
		t.Errorf("Response body = %q, want 'invalid token signature\\n'", body)
	}
}

// T067: Test malformed token returns 401
func TestJWTMiddleware_MalformedToken(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called with malformed token")
	})

	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer not-a-valid-jwt-token")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Response code = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	body := w.Body.String()
	if body != "invalid token signature\n" {
		t.Errorf("Response body = %q, want 'invalid token signature\\n'", body)
	}
}

// T068: Test claims available in handler via GetClaims
func TestJWTMiddleware_ClaimsInContext(t *testing.T) {
	claims := &auth.Claims{
		Sub:   "user456",
		Email: "admin@example.com",
		Roles: []string{"admin", "user"},
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	token, _ := auth.GenerateToken(claims, testSecretKey)

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		extractedClaims, err := auth.GetClaims(r.Context())
		if err != nil {
			t.Fatalf("GetClaims() error = %v", err)
		}

		if extractedClaims.Sub != "user456" {
			t.Errorf("Sub = %v, want user456", extractedClaims.Sub)
		}

		if extractedClaims.Email != "admin@example.com" {
			t.Errorf("Email = %v, want admin@example.com", extractedClaims.Email)
		}

		if len(extractedClaims.Roles) != 2 {
			t.Errorf("Roles length = %d, want 2", len(extractedClaims.Roles))
		}

		w.WriteHeader(http.StatusOK)
	})

	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Response code = %d, want %d", w.Code, http.StatusOK)
	}
}

// T069: Test middleware applies to route groups (multiple routes protected)
func TestJWTMiddleware_MultipleRoutes(t *testing.T) {
	claims := &auth.Claims{
		Sub:   "user123",
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	token, _ := auth.GenerateToken(claims, testSecretKey)

	middleware := auth.JWTMiddleware(testSecretKey)

	// Test multiple handlers
	handler1Called := false
	handler1 := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler1Called = true
		w.WriteHeader(http.StatusOK)
	})

	handler2Called := false
	handler2 := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler2Called = true
		w.WriteHeader(http.StatusOK)
	})

	protectedHandler1 := middleware(handler1)
	protectedHandler2 := middleware(handler2)

	// Test first route
	req1 := httptest.NewRequest("GET", "/route1", nil)
	req1.Header.Set("Authorization", "Bearer "+token)
	w1 := httptest.NewRecorder()
	protectedHandler1.ServeHTTP(w1, req1)

	if !handler1Called {
		t.Error("Handler 1 was not called")
	}
	if w1.Code != http.StatusOK {
		t.Errorf("Route 1 response code = %d, want %d", w1.Code, http.StatusOK)
	}

	// Test second route
	req2 := httptest.NewRequest("GET", "/route2", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	protectedHandler2.ServeHTTP(w2, req2)

	if !handler2Called {
		t.Error("Handler 2 was not called")
	}
	if w2.Code != http.StatusOK {
		t.Errorf("Route 2 response code = %d, want %d", w2.Code, http.StatusOK)
	}
}

// T084: Benchmark middleware overhead
func BenchmarkJWTMiddleware(b *testing.B) {
	claims := &auth.Claims{
		Sub:   "user123",
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	token, _ := auth.GenerateToken(claims, testSecretKey)

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := auth.JWTMiddleware(testSecretKey)
	handler := middleware(testHandler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)
	}
}

// T086: Test refresh token can generate new access token
func TestTokenRefresh_NewAccessToken(t *testing.T) {
	userID := "user123"

	// Generate refresh token
	refreshToken, err := auth.GenerateRefreshToken(userID, testSecretKey)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	// Validate refresh token
	refreshClaims, err := auth.ValidateToken(refreshToken, testSecretKey)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	// Generate new access token from refresh claims
	newAccessClaims := &auth.Claims{
		Sub:   refreshClaims.Sub,
		Email: "user@example.com",
		Roles: []string{"user"},
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	newAccessToken, err := auth.GenerateToken(newAccessClaims, testSecretKey)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	// Verify new access token is valid
	_, err = auth.ValidateToken(newAccessToken, testSecretKey)
	if err != nil {
		t.Errorf("New access token validation error = %v, want nil", err)
	}
}

// T087: Test expired refresh token cannot generate new access token
func TestTokenRefresh_ExpiredRefreshToken(t *testing.T) {
	// Create expired refresh token manually
	expiredClaims := &auth.Claims{
		Sub: "user123",
		Iat: time.Now().Add(-8 * 24 * time.Hour).Unix(),
		Exp: time.Now().Add(-1 * time.Hour).Unix(), // Expired
		Jti: uuid.New().String(),
		Custom: map[string]interface{}{
			"type": "refresh",
		},
	}

	expiredRefreshToken, _ := auth.GenerateToken(expiredClaims, testSecretKey)

	// Try to validate expired refresh token
	_, err := auth.ValidateToken(expiredRefreshToken, testSecretKey)

	if err == nil {
		t.Error("ValidateToken() with expired refresh token should return error")
	}
}

// T088: Test refresh token has type="refresh" claim
func TestTokenRefresh_TypeClaim(t *testing.T) {
	userID := "user123"

	refreshToken, err := auth.GenerateRefreshToken(userID, testSecretKey)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	claims, err := auth.ValidateToken(refreshToken, testSecretKey)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if !auth.IsRefreshToken(claims) {
		t.Error("IsRefreshToken() returned false, want true")
	}
}

// T089: Test new access token has fresh expiration
func TestTokenRefresh_FreshExpiration(t *testing.T) {
	userID := "user123"

	// Generate initial tokens
	oldAccessClaims := &auth.Claims{
		Sub:   userID,
		Email: "test@example.com",
		Iat:   time.Now().Add(-10 * time.Minute).Unix(),
		Exp:   time.Now().Add(5 * time.Minute).Unix(), // Expiring soon
		Jti:   uuid.New().String(),
	}

	oldAccessToken, _ := auth.GenerateToken(oldAccessClaims, testSecretKey)
	oldParsed, _ := auth.ValidateToken(oldAccessToken, testSecretKey)

	// Simulate refresh flow
	time.Sleep(1 * time.Second)

	newAccessClaims := &auth.Claims{
		Sub:   userID,
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(), // Fresh 15 min
		Jti:   uuid.New().String(),
	}

	newAccessToken, _ := auth.GenerateToken(newAccessClaims, testSecretKey)
	newParsed, _ := auth.ValidateToken(newAccessToken, testSecretKey)

	// New token should have later expiration
	if newParsed.Exp <= oldParsed.Exp {
		t.Errorf("New token exp (%d) should be > old token exp (%d)", newParsed.Exp, oldParsed.Exp)
	}
}

// T090: Test refresh tokens have longer expiration than access tokens
func TestTokenRefresh_LongerExpiration(t *testing.T) {
	userID := "user123"

	accessClaims := &auth.Claims{
		Sub:   userID,
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	accessToken, _ := auth.GenerateToken(accessClaims, testSecretKey)
	refreshToken, _ := auth.GenerateRefreshToken(userID, testSecretKey)

	accessParsed, _ := auth.ValidateToken(accessToken, testSecretKey)
	refreshParsed, _ := auth.ValidateToken(refreshToken, testSecretKey)

	// Refresh token should have much longer expiration (7 days vs 15 min)
	if refreshParsed.Exp <= accessParsed.Exp {
		t.Errorf("Refresh token exp (%d) should be > access token exp (%d)", refreshParsed.Exp, accessParsed.Exp)
	}

	// Verify the difference is significant (should be ~7 days)
	expirationDiff := refreshParsed.Exp - accessParsed.Exp
	expectedDiff := int64(7 * 24 * 60 * 60) // 7 days in seconds

	// Allow 30 minute tolerance (for token generation time differences)
	tolerance := int64(30 * 60)
	if expirationDiff < expectedDiff-tolerance || expirationDiff > expectedDiff+tolerance {
		t.Errorf("Expiration difference = %d seconds, want ~%d seconds (7 days)", expirationDiff, expectedDiff)
	}
}

// T091: Test old access token expires naturally after refresh (stateless)
func TestTokenRefresh_StatelessExpiration(t *testing.T) {
	userID := "user123"

	// Create an access token that expires in 1 second
	shortLivedClaims := &auth.Claims{
		Sub:   userID,
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(1 * time.Second).Unix(),
		Jti:   uuid.New().String(),
	}

	oldAccessToken, _ := auth.GenerateToken(shortLivedClaims, testSecretKey)

	// Verify token is currently valid
	_, err := auth.ValidateToken(oldAccessToken, testSecretKey)
	if err != nil {
		t.Fatalf("Old token should be valid initially, got error: %v", err)
	}

	// Generate new access token (simulate refresh)
	newAccessClaims := &auth.Claims{
		Sub:   userID,
		Email: "test@example.com",
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	newAccessToken, _ := auth.GenerateToken(newAccessClaims, testSecretKey)

	// New token should be valid
	_, err = auth.ValidateToken(newAccessToken, testSecretKey)
	if err != nil {
		t.Fatalf("New token should be valid, got error: %v", err)
	}

	// Wait for old token to expire naturally
	time.Sleep(2 * time.Second)

	// Old token should now be expired (no active invalidation, just natural expiration)
	_, err = auth.ValidateToken(oldAccessToken, testSecretKey)
	if err == nil {
		t.Error("Old token should be expired after its TTL, but validation succeeded")
	}
}
