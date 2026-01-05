package auth

import (
	"errors"
	"strings"
	"testing"
)

// T012: Test successful password hashing
func TestHashPassword_Success(t *testing.T) {
	password := "SecureP@ssw0rd123"

	hash, err := HashPassword(password)

	if err != nil {
		t.Errorf("HashPassword() error = %v, want nil", err)
	}

	if hash == "" {
		t.Error("HashPassword() returned empty hash")
	}

	if hash == password {
		t.Error("HashPassword() returned plaintext password instead of hash")
	}

	// Bcrypt hashes should start with $2a$ and be ~60 characters
	if !strings.HasPrefix(hash, "$2a$") && !strings.HasPrefix(hash, "$2b$") {
		t.Errorf("HashPassword() hash doesn't start with bcrypt prefix, got %v", hash[:4])
	}
}

// T013: Test password >72 bytes returns error
func TestHashPassword_TooLong(t *testing.T) {
	// Create a password longer than 72 bytes
	password := strings.Repeat("a", 73)

	_, err := HashPassword(password)

	if !errors.Is(err, ErrPasswordTooLong) {
		t.Errorf("HashPassword() error = %v, want ErrPasswordTooLong", err)
	}
}

// T014: Test same password produces different hashes (unique salts)
func TestHashPassword_UniqueSalts(t *testing.T) {
	password := "TestP@ssword123"

	hash1, err1 := HashPassword(password)
	hash2, err2 := HashPassword(password)

	if err1 != nil || err2 != nil {
		t.Fatalf("HashPassword() errors: %v, %v", err1, err2)
	}

	if hash1 == hash2 {
		t.Error("HashPassword() produced identical hashes for same password (salts not unique)")
	}
}

// T015: Test correct password validates successfully
func TestValidatePassword_Correct(t *testing.T) {
	password := "ValidP@ssw0rd123"
	hash, _ := HashPassword(password)

	err := ValidatePassword(password, hash)

	if err != nil {
		t.Errorf("ValidatePassword() error = %v, want nil for correct password", err)
	}
}

// T016: Test incorrect password returns error
func TestValidatePassword_Incorrect(t *testing.T) {
	password := "CorrectP@ss123"
	wrongPassword := "WrongP@ss123"
	hash, _ := HashPassword(password)

	err := ValidatePassword(wrongPassword, hash)

	if !errors.Is(err, ErrInvalidPassword) {
		t.Errorf("ValidatePassword() error = %v, want ErrInvalidPassword", err)
	}
}

// T017: Test invalid hash format returns error
func TestValidatePassword_InvalidHash(t *testing.T) {
	password := "TestP@ss123"
	invalidHash := "not-a-valid-bcrypt-hash"

	err := ValidatePassword(password, invalidHash)

	if !errors.Is(err, ErrInvalidHash) {
		t.Errorf("ValidatePassword() error = %v, want ErrInvalidHash", err)
	}
}

// T018: Test password <8 chars returns error
func TestValidatePasswordStrength_TooShort(t *testing.T) {
	password := "Short1!"

	err := ValidatePasswordStrength(password)

	if !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("ValidatePasswordStrength() error = %v, want ErrPasswordTooShort", err)
	}
}

// T019: Test password missing uppercase returns error
func TestValidatePasswordStrength_MissingUppercase(t *testing.T) {
	password := "lowercase123!"

	err := ValidatePasswordStrength(password)

	if !errors.Is(err, ErrPasswordMissingUppercase) {
		t.Errorf("ValidatePasswordStrength() error = %v, want ErrPasswordMissingUppercase", err)
	}
}

// T020: Test password missing lowercase returns error
func TestValidatePasswordStrength_MissingLowercase(t *testing.T) {
	password := "UPPERCASE123!"

	err := ValidatePasswordStrength(password)

	if !errors.Is(err, ErrPasswordMissingLowercase) {
		t.Errorf("ValidatePasswordStrength() error = %v, want ErrPasswordMissingLowercase", err)
	}
}

// T021: Test password missing number returns error
func TestValidatePasswordStrength_MissingNumber(t *testing.T) {
	password := "NoNumbers!"

	err := ValidatePasswordStrength(password)

	if !errors.Is(err, ErrPasswordMissingNumber) {
		t.Errorf("ValidatePasswordStrength() error = %v, want ErrPasswordMissingNumber", err)
	}
}

// T022: Test password missing special char returns error
func TestValidatePasswordStrength_MissingSpecial(t *testing.T) {
	password := "NoSpecial123"

	err := ValidatePasswordStrength(password)

	if !errors.Is(err, ErrPasswordMissingSpecial) {
		t.Errorf("ValidatePasswordStrength() error = %v, want ErrPasswordMissingSpecial", err)
	}
}

// T023: Test valid strong password returns nil
func TestValidatePasswordStrength_Valid(t *testing.T) {
	passwords := []string{
		"ValidP@ssw0rd",
		"Str0ng!Pass",
		"C0mplex#Secret",
		"MyP@ssw0rd123",
	}

	for _, password := range passwords {
		err := ValidatePasswordStrength(password)

		if err != nil {
			t.Errorf("ValidatePasswordStrength() error = %v, want nil for password: %s", err, password)
		}
	}
}

// T030: Benchmark for HashPassword (target: <200ms at p95)
func BenchmarkHashPassword(b *testing.B) {
	password := "TestP@ssw0rd123"

	for i := 0; i < b.N; i++ {
		_, err := HashPassword(password)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// T031: Benchmark for ValidatePassword
func BenchmarkValidatePassword(b *testing.B) {
	password := "TestP@ssw0rd123"
	hash, _ := HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := ValidatePassword(password, hash)
		if err != nil {
			b.Fatal(err)
		}
	}
}
