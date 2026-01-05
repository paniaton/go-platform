package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// Default token expiration times
	defaultAccessTokenTTL  = 15 * time.Minute
	defaultRefreshTokenTTL = 7 * 24 * time.Hour // 7 days

	// Minimum secret key length (256 bits for HS256)
	minSecretKeyLength = 32
)

// GenerateToken generates a signed JWT token containing user claims.
// Uses HS256 (HMAC-SHA256) signing algorithm with the provided secret key.
//
// The claims parameter must contain all required fields: Sub, Iat, Exp, Jti.
// Secret key must be at least 32 bytes (256 bits).
//
// Returns ErrInvalidClaims if required claims are missing.
// Returns ErrInvalidSecretKey if the secret key is too short.
// Returns ErrTokenGenerationFailed if JWT signing fails.
//
// Example:
//
//	claims := &auth.Claims{
//	    Sub:   userID,
//	    Email: userEmail,
//	    Roles: []string{"user"},
//	    Iat:   time.Now().Unix(),
//	    Exp:   time.Now().Add(15 * time.Minute).Unix(),
//	    Jti:   uuid.New().String(),
//	}
//	token, err := auth.GenerateToken(claims, secretKey)
func GenerateToken(claims *Claims, secretKey []byte) (string, error) {
	// Validate secret key length
	if len(secretKey) < minSecretKeyLength {
		return "", ErrInvalidSecretKey
	}

	// Validate required claims
	if err := validateClaims(claims); err != nil {
		return "", err
	}

	// Create JWT token with HS256 algorithm
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsToMapClaims(claims))

	// Sign the token
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", ErrTokenGenerationFailed
	}

	return tokenString, nil
}

// GenerateRefreshToken generates a long-lived refresh token with minimal claims.
// Refresh tokens contain only the user ID and type="refresh" claim, with a
// longer expiration time (default 7 days) compared to access tokens.
//
// Returns ErrInvalidUserID if userID is empty.
// Returns ErrInvalidSecretKey if the secret key is too short.
// Returns ErrTokenGenerationFailed if JWT signing fails.
//
// Example:
//
//	refreshToken, err := auth.GenerateRefreshToken(userID, secretKey)
//	if err != nil {
//	    // Handle error
//	}
//	// Return refresh token to client alongside access token
func GenerateRefreshToken(userID string, secretKey []byte) (string, error) {
	// Validate user ID
	if userID == "" {
		return "", ErrInvalidUserID
	}

	// Validate secret key length
	if len(secretKey) < minSecretKeyLength {
		return "", ErrInvalidSecretKey
	}

	// Create minimal claims for refresh token
	now := time.Now()
	claims := &Claims{
		Sub: userID,
		Iat: now.Unix(),
		Exp: now.Add(defaultRefreshTokenTTL).Unix(),
		Jti: uuid.New().String(),
		Custom: map[string]interface{}{
			"type": "refresh",
		},
	}

	// Generate token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsToMapClaims(claims))

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", ErrTokenGenerationFailed
	}

	return tokenString, nil
}

// ValidateToken parses and validates a JWT token, returning the claims.
// Validates the signature, expiration time, and required claims.
//
// Returns ErrMalformedToken if the token structure is invalid.
// Returns ErrInvalidSignature if signature verification fails.
// Returns ErrExpiredToken if the token has expired.
// Returns ErrMissingClaims if required claims are absent.
//
// Example:
//
//	claims, err := auth.ValidateToken(tokenString, secretKey)
//	if err != nil {
//	    if errors.Is(err, auth.ErrExpiredToken) {
//	        // Token expired
//	    }
//	    // Other validation error
//	}
//	// Use claims.Sub, claims.Email, claims.Roles
func ValidateToken(tokenString string, secretKey []byte) (*Claims, error) {
	// Validate secret key length
	if len(secretKey) < minSecretKeyLength {
		return nil, ErrInvalidSecretKey
	}

	// Parse token with validation
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method is HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidSignature
		}
		return secretKey, nil
	})

	if err != nil {
		// Check for specific JWT errors
		if err.Error() == "token has invalid claims: token is expired" || err.Error() == "token is expired" {
			return nil, ErrExpiredToken
		}
		if err == jwt.ErrTokenMalformed {
			return nil, ErrMalformedToken
		}
		if err == jwt.ErrTokenSignatureInvalid {
			return nil, ErrInvalidSignature
		}
		// Default to invalid signature for other errors
		return nil, ErrInvalidSignature
	}

	// Check if token is valid
	if !token.Valid {
		return nil, ErrInvalidSignature
	}

	// Extract claims
	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrMissingClaims
	}

	// Convert MapClaims to Claims struct
	claims, err := mapClaimsToClaims(mapClaims)
	if err != nil {
		return nil, err
	}

	// Validate required claims
	if err := validateClaims(claims); err != nil {
		return nil, err
	}

	// Check expiration manually (additional validation)
	if time.Now().Unix() > claims.Exp {
		return nil, ErrExpiredToken
	}

	return claims, nil
}

// IsRefreshToken checks if a token is a refresh token by examining the type claim.
// Returns true if the token contains type="refresh" in its claims.
//
// Example:
//
//	claims, _ := auth.ValidateToken(token, secretKey)
//	if auth.IsRefreshToken(claims) {
//	    // Handle refresh token
//	}
func IsRefreshToken(claims *Claims) bool {
	if claims.Custom == nil {
		return false
	}
	tokenType, ok := claims.Custom["type"].(string)
	return ok && tokenType == "refresh"
}

// validateClaims checks that all required JWT claims are present and valid.
func validateClaims(claims *Claims) error {
	if claims == nil {
		return ErrInvalidClaims
	}

	// Check required claims
	if claims.Sub == "" {
		return ErrInvalidClaims
	}
	if claims.Iat == 0 {
		return ErrInvalidClaims
	}
	if claims.Exp == 0 {
		return ErrInvalidClaims
	}
	if claims.Jti == "" {
		return ErrInvalidClaims
	}

	return nil
}

// claimsToMapClaims converts our Claims struct to jwt.MapClaims for token generation.
func claimsToMapClaims(claims *Claims) jwt.MapClaims {
	mapClaims := jwt.MapClaims{
		"sub": claims.Sub,
		"iat": claims.Iat,
		"exp": claims.Exp,
		"jti": claims.Jti,
	}

	// Add optional custom claims
	if claims.Email != "" {
		mapClaims["email"] = claims.Email
	}
	if len(claims.Roles) > 0 {
		mapClaims["roles"] = claims.Roles
	}
	if len(claims.Permissions) > 0 {
		mapClaims["permissions"] = claims.Permissions
	}

	// Add any additional custom claims
	if claims.Custom != nil {
		for key, value := range claims.Custom {
			mapClaims[key] = value
		}
	}

	return mapClaims
}

// mapClaimsToClaims converts jwt.MapClaims to our Claims struct.
func mapClaimsToClaims(mapClaims jwt.MapClaims) (*Claims, error) {
	claims := &Claims{
		Custom: make(map[string]interface{}),
	}

	// Extract standard claims
	if sub, ok := mapClaims["sub"].(string); ok {
		claims.Sub = sub
	}

	// Handle numeric claims (can be float64 from JSON)
	if iat, ok := mapClaims["iat"].(float64); ok {
		claims.Iat = int64(iat)
	}
	if exp, ok := mapClaims["exp"].(float64); ok {
		claims.Exp = int64(exp)
	}

	if jti, ok := mapClaims["jti"].(string); ok {
		claims.Jti = jti
	}

	// Extract optional custom claims
	if email, ok := mapClaims["email"].(string); ok {
		claims.Email = email
	}

	// Handle roles array
	if rolesInterface, ok := mapClaims["roles"].([]interface{}); ok {
		roles := make([]string, 0, len(rolesInterface))
		for _, r := range rolesInterface {
			if roleStr, ok := r.(string); ok {
				roles = append(roles, roleStr)
			}
		}
		claims.Roles = roles
	}

	// Handle permissions array
	if permsInterface, ok := mapClaims["permissions"].([]interface{}); ok {
		permissions := make([]string, 0, len(permsInterface))
		for _, p := range permsInterface {
			if permStr, ok := p.(string); ok {
				permissions = append(permissions, permStr)
			}
		}
		claims.Permissions = permissions
	}

	// Store any other custom claims
	standardKeys := map[string]bool{
		"sub": true, "iat": true, "exp": true, "jti": true,
		"email": true, "roles": true, "permissions": true,
	}

	for key, value := range mapClaims {
		if !standardKeys[key] {
			claims.Custom[key] = value
		}
	}

	return claims, nil
}
