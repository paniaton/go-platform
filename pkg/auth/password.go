package auth

import (
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const (
	// bcryptCost is the cost factor for bcrypt hashing (2^12 = 4096 rounds)
	// This is the minimum recommended value for 2025 security standards
	bcryptCost = 12

	// maxPasswordLength is bcrypt's maximum password length (72 bytes)
	maxPasswordLength = 72

	// minPasswordLength is the minimum required password length
	minPasswordLength = 8
)

// HashPassword hashes a plaintext password using bcrypt with cost factor 12.
// The returned hash is safe to store in a database and includes a unique salt.
//
// Returns ErrPasswordTooLong if the password exceeds 72 bytes (bcrypt limitation).
// Returns ErrHashingFailed if the bcrypt operation fails.
//
// Example:
//
//	hash, err := auth.HashPassword("SecureP@ssw0rd123")
//	if err != nil {
//	    // Handle error
//	}
//	// Store hash in database
func HashPassword(password string) (string, error) {
	// Check password length (bcrypt limitation)
	if len(password) > maxPasswordLength {
		return "", ErrPasswordTooLong
	}

	// Generate bcrypt hash with cost factor 12
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", ErrHashingFailed
	}

	return string(hashBytes), nil
}

// ValidatePassword validates a plaintext password against a bcrypt hash.
// Uses constant-time comparison to prevent timing attacks.
//
// Returns nil if the password is valid.
// Returns ErrInvalidPassword if the password doesn't match the hash.
// Returns ErrInvalidHash if the hash format is invalid (not bcrypt).
//
// Example:
//
//	err := auth.ValidatePassword(userInput, storedHash)
//	if err != nil {
//	    if errors.Is(err, auth.ErrInvalidPassword) {
//	        // Incorrect password
//	    }
//	}
//	// Password is valid
func ValidatePassword(password, hash string) error {
	// Validate hash format and compare password
	// bcrypt.CompareHashAndPassword uses constant-time comparison
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	if err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			return ErrInvalidPassword
		}
		// Hash format is invalid or other bcrypt error
		return ErrInvalidHash
	}

	return nil
}

// ValidatePasswordStrength validates that a password meets security requirements:
// - At least 8 characters long
// - Contains at least one uppercase letter
// - Contains at least one lowercase letter
// - Contains at least one number
// - Contains at least one special character
//
// Returns the first validation error encountered, or nil if all requirements are met.
//
// Example:
//
//	err := auth.ValidatePasswordStrength(userPassword)
//	if err != nil {
//	    // Return error to user with specific requirements
//	    return fmt.Errorf("password validation failed: %w", err)
//	}
func ValidatePasswordStrength(password string) error {
	// Check minimum length
	if len(password) < minPasswordLength {
		return ErrPasswordTooShort
	}

	// Check maximum length (bcrypt limitation)
	if len(password) > maxPasswordLength {
		return ErrPasswordTooLong
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	// Check character requirements
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	// Return first missing requirement (fast-fail)
	if !hasUpper {
		return ErrPasswordMissingUppercase
	}
	if !hasLower {
		return ErrPasswordMissingLowercase
	}
	if !hasNumber {
		return ErrPasswordMissingNumber
	}
	if !hasSpecial {
		return ErrPasswordMissingSpecial
	}

	return nil
}

// isValidBcryptHash checks if a string looks like a valid bcrypt hash.
// Bcrypt hashes have the format: $2a$[cost]$[22-char salt][31-char hash]
func isValidBcryptHash(hash string) bool {
	return strings.HasPrefix(hash, "$2a$") ||
		strings.HasPrefix(hash, "$2b$") ||
		strings.HasPrefix(hash, "$2y$")
}
