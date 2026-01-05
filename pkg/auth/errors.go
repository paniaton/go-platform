package auth

import "errors"

// Password errors
var (
	// ErrPasswordTooShort indicates the password has fewer than 8 characters
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")

	// ErrPasswordTooLong indicates the password exceeds bcrypt's 72-byte limit
	ErrPasswordTooLong = errors.New("password exceeds maximum length of 72 bytes")

	// ErrPasswordMissingUppercase indicates the password lacks uppercase letters
	ErrPasswordMissingUppercase = errors.New("password must contain at least one uppercase letter")

	// ErrPasswordMissingLowercase indicates the password lacks lowercase letters
	ErrPasswordMissingLowercase = errors.New("password must contain at least one lowercase letter")

	// ErrPasswordMissingNumber indicates the password lacks numeric digits
	ErrPasswordMissingNumber = errors.New("password must contain at least one number")

	// ErrPasswordMissingSpecial indicates the password lacks special characters
	ErrPasswordMissingSpecial = errors.New("password must contain at least one special character")

	// ErrInvalidPassword indicates password validation failed
	ErrInvalidPassword = errors.New("invalid password")

	// ErrInvalidHash indicates the hash format is not valid bcrypt
	ErrInvalidHash = errors.New("invalid bcrypt hash format")

	// ErrHashingFailed indicates the password hashing operation failed
	ErrHashingFailed = errors.New("password hashing failed")
)

// JWT errors
var (
	// ErrInvalidClaims indicates required claims are missing or invalid
	ErrInvalidClaims = errors.New("invalid or missing required claims")

	// ErrInvalidSecretKey indicates the secret key is too short (< 32 bytes)
	ErrInvalidSecretKey = errors.New("secret key must be at least 32 bytes")

	// ErrTokenGenerationFailed indicates JWT signing operation failed
	ErrTokenGenerationFailed = errors.New("token generation failed")

	// ErrMalformedToken indicates the token structure is invalid
	ErrMalformedToken = errors.New("malformed JWT token")

	// ErrInvalidSignature indicates signature verification failed
	ErrInvalidSignature = errors.New("invalid token signature")

	// ErrExpiredToken indicates the token has passed its expiration time
	ErrExpiredToken = errors.New("token has expired")

	// ErrMissingClaims indicates the token is missing required claims
	ErrMissingClaims = errors.New("token missing required claims")
)

// Context errors
var (
	// ErrClaimsNotFound indicates claims are not present in the request context
	ErrClaimsNotFound = errors.New("claims not found in context")

	// ErrInvalidUserID indicates the user ID is empty
	ErrInvalidUserID = errors.New("user ID cannot be empty")
)
