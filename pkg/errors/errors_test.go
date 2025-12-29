package errors

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// T049: Contract test for errors.New() API
func TestNew_Contract(t *testing.T) {
	err := New("test error")

	assert.NotNil(t, err)
	assert.Equal(t, "test error", err.Error())
}

// T050: Error wrapping and unwrapping tests
func TestErrorWrapping(t *testing.T) {
	tests := []struct {
		name           string
		baseErr        error
		wrapMsg        string
		expectedMsg    string
		shouldUnwrap   bool
		unwrappedMsg   string
	}{
		{
			name:         "wrap standard error",
			baseErr:      errors.New("base error"),
			wrapMsg:      "wrapped",
			expectedMsg:  "wrapped: base error",
			shouldUnwrap: true,
			unwrappedMsg: "base error",
		},
		{
			name:         "wrap custom error",
			baseErr:      New("custom error"),
			wrapMsg:      "operation failed",
			expectedMsg:  "operation failed: custom error",
			shouldUnwrap: true,
			unwrappedMsg: "custom error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := Wrap(tt.baseErr, tt.wrapMsg)

			assert.NotNil(t, wrapped)
			assert.Equal(t, tt.expectedMsg, wrapped.Error())

			if tt.shouldUnwrap {
				unwrapped := errors.Unwrap(wrapped)
				assert.NotNil(t, unwrapped)
				assert.Equal(t, tt.unwrappedMsg, unwrapped.Error())
			}
		})
	}
}

// Test Wrapf with formatting
func TestWrapf(t *testing.T) {
	baseErr := errors.New("connection refused")
	wrapped := Wrapf(baseErr, "failed to connect to %s:%d", "localhost", 8080)

	assert.Equal(t, "failed to connect to localhost:8080: connection refused", wrapped.Error())

	unwrapped := errors.Unwrap(wrapped)
	assert.NotNil(t, unwrapped)
	assert.Equal(t, "connection refused", unwrapped.Error())
}

// T051: Error chain and cause tests
func TestErrorChain(t *testing.T) {
	// Create error chain
	root := errors.New("root cause")
	level1 := Wrap(root, "level 1")
	level2 := Wrap(level1, "level 2")
	level3 := Wrap(level2, "level 3")

	// Test chain traversal
	assert.Equal(t, "level 3: level 2: level 1: root cause", level3.Error())

	// Test Is() compatibility
	assert.True(t, errors.Is(level3, root))
	assert.True(t, errors.Is(level2, root))
	assert.True(t, errors.Is(level1, root))
}

// Test Cause() to get root error
func TestCause(t *testing.T) {
	root := errors.New("root cause")
	wrapped := Wrap(Wrap(Wrap(root, "level 1"), "level 2"), "level 3")

	cause := Cause(wrapped)
	assert.Equal(t, root, cause)
}

// Test Cause() with non-wrapped error
func TestCause_NoWrap(t *testing.T) {
	err := errors.New("simple error")
	cause := Cause(err)
	assert.Equal(t, err, cause)
}

// T052: Stack trace capture and formatting tests
func TestStackTrace(t *testing.T) {
	err := New("error with stack")

	// Verify error has stack trace
	stack := fmt.Sprintf("%+v", err)
	assert.Contains(t, stack, "error with stack")
	assert.Contains(t, stack, "errors_test.go") // Should contain file name
	assert.Contains(t, stack, "TestStackTrace") // Should contain function name
}

// Test stack trace preservation through wrapping
func TestStackTrace_Preserved(t *testing.T) {
	original := New("original error")
	wrapped := Wrap(original, "wrapped")

	// Stack trace should come from original error
	stack := fmt.Sprintf("%+v", wrapped)
	assert.Contains(t, stack, "original error")
	assert.Contains(t, stack, "TestStackTrace_Preserved")
}

// Test that wrapping standard errors adds stack trace
func TestStackTrace_AddedOnWrap(t *testing.T) {
	stdErr := errors.New("standard error")
	wrapped := Wrap(stdErr, "wrapped standard error")

	stack := fmt.Sprintf("%+v", wrapped)
	assert.Contains(t, stack, "standard error")
	assert.Contains(t, stack, "errors_test.go")
}

// T053: Error type classification tests
func TestErrorTypes(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		checkFunc func(error) bool
		expected  bool
	}{
		{
			name:      "validation error",
			err:       NewValidation("invalid input", "field", "email"),
			checkFunc: IsValidation,
			expected:  true,
		},
		{
			name:      "not found error",
			err:       NewNotFound("resource", "user-123"),
			checkFunc: IsNotFound,
			expected:  true,
		},
		{
			name:      "conflict error",
			err:       NewConflict("resource", "duplicate key"),
			checkFunc: IsConflict,
			expected:  true,
		},
		{
			name:      "internal error",
			err:       NewInternal("database connection failed"),
			checkFunc: IsInternal,
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.checkFunc(tt.err))
		})
	}
}

// Test error type preservation through wrapping
func TestErrorTypes_PreservedThroughWrapping(t *testing.T) {
	validationErr := NewValidation("invalid email", "email", "not-an-email")
	wrapped := Wrap(validationErr, "user creation failed")
	doubleWrapped := Wrap(wrapped, "API call failed")

	// Should still be identifiable as validation error
	assert.True(t, IsValidation(doubleWrapped))
	assert.True(t, IsValidation(wrapped))
	assert.True(t, IsValidation(validationErr))
}

// T054: Custom error types tests
func TestValidationError(t *testing.T) {
	err := NewValidation("email is required", "email", "")

	assert.Equal(t, "validation error: email is required", err.Error())
	assert.True(t, IsValidation(err))

	// Test field access
	if ve, ok := err.(*ValidationError); ok {
		assert.Equal(t, "email", ve.Field)
		assert.Equal(t, "", ve.Value)
	} else {
		t.Fatal("expected ValidationError type")
	}
}

func TestNotFoundError(t *testing.T) {
	err := NewNotFound("user", "user-123")

	assert.Equal(t, "not found: user 'user-123'", err.Error())
	assert.True(t, IsNotFound(err))

	// Test resource access
	if nf, ok := err.(*NotFoundError); ok {
		assert.Equal(t, "user", nf.Resource)
		assert.Equal(t, "user-123", nf.ID)
	} else {
		t.Fatal("expected NotFoundError type")
	}
}

func TestConflictError(t *testing.T) {
	err := NewConflict("user", "email already exists")

	assert.Contains(t, err.Error(), "conflict")
	assert.Contains(t, err.Error(), "user")
	assert.True(t, IsConflict(err))
}

func TestInternalError(t *testing.T) {
	err := NewInternal("database connection failed")

	assert.Contains(t, err.Error(), "internal error")
	assert.True(t, IsInternal(err))
}

// Test nil error handling
func TestNilError(t *testing.T) {
	assert.Nil(t, Wrap(nil, "wrapping nil"))
	assert.Nil(t, Cause(nil))
	assert.False(t, IsValidation(nil))
	assert.False(t, IsNotFound(nil))
	assert.False(t, IsConflict(nil))
	assert.False(t, IsInternal(nil))
}

// Test error formatting
func TestErrorFormatting(t *testing.T) {
	err := New("test error")

	// Test %s formatting
	sFormat := fmt.Sprintf("%s", err)
	assert.Equal(t, "test error", sFormat)

	// Test %v formatting
	vFormat := fmt.Sprintf("%v", err)
	assert.Equal(t, "test error", vFormat)

	// Test %+v formatting (with stack trace)
	detailedFormat := fmt.Sprintf("%+v", err)
	assert.Contains(t, detailedFormat, "test error")
	assert.True(t, len(detailedFormat) > len(sFormat))
}

// Benchmark error creation
func BenchmarkNew(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = New("benchmark error")
	}
}

// Benchmark error wrapping
func BenchmarkWrap(b *testing.B) {
	baseErr := errors.New("base error")
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = Wrap(baseErr, "wrapped")
	}
}

// Benchmark error type checking
func BenchmarkIsValidation(b *testing.B) {
	err := NewValidation("test", "field", "value")
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = IsValidation(err)
	}
}
