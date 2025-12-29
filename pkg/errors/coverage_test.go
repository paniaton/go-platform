package errors

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Additional tests to increase coverage

// Test StackTrace() method on fundamental error
func TestFundamental_StackTrace(t *testing.T) {
	err := New("test error")
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
		assert.True(t, len(trace) > 0)
	} else {
		t.Fatal("expected error to have stack trace")
	}
}

// Test wrappedError StackTrace
func TestWrappedError_StackTrace(t *testing.T) {
	baseErr := errors.New("base")
	wrapped := Wrap(baseErr, "wrapped")

	if st, ok := wrapped.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
	} else {
		t.Fatal("expected wrapped error to have stack trace")
	}
}

// Test withStack type through errors that already have stack traces
func TestWithStack_Methods(t *testing.T) {
	original := New("original")
	wrapped := Wrap(original, "wrapped")

	// Test Unwrap
	unwrapped := errors.Unwrap(wrapped)
	assert.NotNil(t, unwrapped)
	assert.Equal(t, "original", unwrapped.Error())

	// Test StackTrace preservation
	if st, ok := wrapped.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
	}
}

// Test Format methods with different verbs
func TestFormat_AllVerbs(t *testing.T) {
	err := New("test error")

	// Test %s
	sFormat := fmt.Sprintf("%s", err)
	assert.Equal(t, "test error", sFormat)

	// Test %v
	vFormat := fmt.Sprintf("%v", err)
	assert.Equal(t, "test error", vFormat)

	// Test %+v (with stack)
	detailedFormat := fmt.Sprintf("%+v", err)
	assert.Contains(t, detailedFormat, "test error")
	assert.Contains(t, detailedFormat, "coverage_test.go")

	// Test %q
	qFormat := fmt.Sprintf("%q", err)
	assert.Contains(t, qFormat, "test error")
}

// Test wrappedError formatting
func TestWrappedError_Format(t *testing.T) {
	baseErr := errors.New("base error")
	wrapped := Wrap(baseErr, "wrapped")

	// Test %s
	sFormat := fmt.Sprintf("%s", wrapped)
	assert.Equal(t, "wrapped: base error", sFormat)

	// Test %v
	vFormat := fmt.Sprintf("%v", wrapped)
	assert.Equal(t, "wrapped: base error", vFormat)

	// Test %+v
	detailedFormat := fmt.Sprintf("%+v", wrapped)
	assert.Contains(t, detailedFormat, "wrapped: base error")

	// Test %q
	qFormat := fmt.Sprintf("%q", wrapped)
	assert.Contains(t, qFormat, "wrapped: base error")
}

// Test withMessage formatting
func TestWithMessage_Format(t *testing.T) {
	original := New("original")
	wrapped := Wrap(original, "wrapped")

	// %+v should show the full chain
	detailed := fmt.Sprintf("%+v", wrapped)
	assert.Contains(t, detailed, "original")
	assert.Contains(t, detailed, "wrapped")
}

// Test Wrapf with nil
func TestWrapf_Nil(t *testing.T) {
	err := Wrapf(nil, "message %s", "arg")
	assert.Nil(t, err)
}

// Test Cause with deeply nested errors
func TestCause_DeepNesting(t *testing.T) {
	root := errors.New("root")
	level1 := Wrap(root, "level1")
	level2 := Wrap(level1, "level2")
	level3 := Wrap(level2, "level3")
	level4 := Wrap(level3, "level4")

	cause := Cause(level4)
	assert.Equal(t, root, cause)
}

// Test ValidationError StackTrace and Format
func TestValidationError_StackTraceAndFormat(t *testing.T) {
	err := NewValidation("invalid email", "email", "notanemail")

	// Test StackTrace
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
	}

	// Test %+v formatting
	detailed := fmt.Sprintf("%+v", err)
	assert.Contains(t, detailed, "validation error")
	assert.Contains(t, detailed, "coverage_test.go")

	// Test %s formatting
	simple := fmt.Sprintf("%s", err)
	assert.Equal(t, "validation error: invalid email", simple)
}

// Test NotFoundError StackTrace and Format
func TestNotFoundError_StackTraceAndFormat(t *testing.T) {
	err := NewNotFound("user", "123")

	// Test StackTrace
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
	}

	// Test %+v formatting
	detailed := fmt.Sprintf("%+v", err)
	assert.Contains(t, detailed, "not found")
	assert.Contains(t, detailed, "coverage_test.go")

	// Test %s formatting
	simple := fmt.Sprintf("%s", err)
	assert.Contains(t, simple, "not found")
}

// Test ConflictError StackTrace and Format
func TestConflictError_StackTraceAndFormat(t *testing.T) {
	err := NewConflict("user", "duplicate key")

	// Test StackTrace
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
	}

	// Test %+v formatting
	detailed := fmt.Sprintf("%+v", err)
	assert.Contains(t, detailed, "conflict")
	assert.Contains(t, detailed, "coverage_test.go")
}

// Test InternalError StackTrace and Format
func TestInternalError_StackTraceAndFormat(t *testing.T) {
	err := NewInternal("database failed")

	// Test StackTrace
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		assert.NotNil(t, trace)
	}

	// Test %+v formatting
	detailed := fmt.Sprintf("%+v", err)
	assert.Contains(t, detailed, "internal error")
	assert.Contains(t, detailed, "coverage_test.go")
}

// Test Frame formatting methods
func TestFrame_Format(t *testing.T) {
	err := New("test")
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		if len(trace) > 0 {
			frame := Frame(trace[0])

			// Test %s
			s := fmt.Sprintf("%s", frame)
			assert.NotEmpty(t, s)

			// Test %+s
			plusS := fmt.Sprintf("%+s", frame)
			assert.Contains(t, plusS, "TestFrame_Format")

			// Test %d
			d := fmt.Sprintf("%d", frame)
			assert.NotEmpty(t, d)

			// Test %n
			n := fmt.Sprintf("%n", frame)
			assert.Contains(t, n, "TestFrame_Format")

			// Test %v
			v := fmt.Sprintf("%v", frame)
			assert.NotEmpty(t, v)
		}
	}
}

// Test StackTrace Format method
func TestStackTrace_Format(t *testing.T) {
	err := New("test")
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()

		// Test %+v formatting
		formatted := fmt.Sprintf("%+v", trace)
		assert.NotEmpty(t, formatted)
		assert.Contains(t, formatted, "\n")
	}
}

// Test frame methods with unknown PC
func TestFrame_UnknownPC(t *testing.T) {
	// Create a frame with invalid PC
	frame := Frame(0)

	// Test methods return safe values for unknown frames
	assert.NotPanics(t, func() {
		_ = frame.file()
		_ = frame.line()
		_ = frame.name()
	})
}

// Test error chain with mixed types
func TestMixedErrorChain(t *testing.T) {
	// Create a chain with different error types
	base := NewValidation("invalid input", "field", "value")
	wrapped1 := Wrap(base, "processing failed")
	wrapped2 := Wrap(wrapped1, "operation failed")

	// Should still identify as validation error
	assert.True(t, IsValidation(wrapped2))

	// Should be able to extract via errors.As
	var ve *ValidationError
	if errors.As(wrapped2, &ve) {
		assert.Equal(t, "field", ve.Field)
		assert.Equal(t, "value", ve.Value)
	} else {
		t.Fatal("expected to extract ValidationError")
	}
}

// Test that stack traces contain function names
func TestStackTrace_ContainsFunctionNames(t *testing.T) {
	err := createErrorInFunction()

	stack := fmt.Sprintf("%+v", err)
	assert.Contains(t, stack, "createErrorInFunction")
	assert.Contains(t, stack, "TestStackTrace_ContainsFunctionNames")
}

func createErrorInFunction() error {
	return New("error from function")
}

// Test StackTrace().StackTrace() method
func TestStackTrace_StackTraceMethod(t *testing.T) {
	err := New("test")
	if st, ok := err.(stackTracer); ok {
		trace := st.StackTrace()
		// StackTrace type also implements StackTrace() method
		trace2 := trace.StackTrace()
		assert.Equal(t, trace, trace2)
	}
}

// Test error formatting with standard library errors
func TestStandardError_Wrapping(t *testing.T) {
	stdErr := errors.New("standard error")
	wrapped := Wrap(stdErr, "wrapped")

	// Should have stack trace
	stack := fmt.Sprintf("%+v", wrapped)
	assert.Contains(t, stack, "wrapped: standard error")
	assert.True(t, strings.Contains(stack, "coverage_test.go") || strings.Contains(stack, "errors"))
}
