package errors

import (
	"fmt"
	"io"
)

// fundamental is the basic error type with a message and stack trace
type fundamental struct {
	msg   string
	stack StackTrace
}

// Error returns the error message
func (f *fundamental) Error() string {
	return f.msg
}

// StackTrace returns the stack trace for this error
func (f *fundamental) StackTrace() StackTrace {
	return f.stack
}

// Format implements fmt.Formatter for rich error formatting
func (f *fundamental) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			io.WriteString(s, f.msg)
			f.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		io.WriteString(s, f.msg)
	case 'q':
		fmt.Fprintf(s, "%q", f.msg)
	}
}

// New creates a new error with the given message and captures a stack trace
func New(message string) error {
	return &fundamental{
		msg:   message,
		stack: captureStack(1),
	}
}

// withMessage wraps an error with an additional message
type withMessage struct {
	cause error
	msg   string
}

// Error returns the full error message including the cause
func (w *withMessage) Error() string {
	return w.msg + ": " + w.cause.Error()
}

// Unwrap returns the underlying error
func (w *withMessage) Unwrap() error {
	return w.cause
}

// Format implements fmt.Formatter
func (w *withMessage) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "%+v\n", w.Unwrap())
			io.WriteString(s, w.msg)
			return
		}
		fallthrough
	case 's', 'q':
		io.WriteString(s, w.Error())
	}
}

// withStack wraps an error with a stack trace
type withStack struct {
	error
	stack StackTrace
}

// Unwrap returns the underlying error
func (w *withStack) Unwrap() error {
	return w.error
}

// StackTrace returns the stack trace
func (w *withStack) StackTrace() StackTrace {
	return w.stack
}

// Format implements fmt.Formatter
func (w *withStack) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "%+v", w.error)
			w.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		io.WriteString(s, w.Error())
	case 'q':
		fmt.Fprintf(s, "%q", w.Error())
	}
}

// wrappedError combines message and stack in one wrapper
type wrappedError struct {
	cause error
	msg   string
	stack StackTrace
}

// Error returns the full error message
func (w *wrappedError) Error() string {
	return w.msg + ": " + w.cause.Error()
}

// Unwrap returns the underlying error
func (w *wrappedError) Unwrap() error {
	return w.cause
}

// StackTrace returns the stack trace
func (w *wrappedError) StackTrace() StackTrace {
	return w.stack
}

// Format implements fmt.Formatter
func (w *wrappedError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			io.WriteString(s, w.Error())
			w.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		io.WriteString(s, w.Error())
	case 'q':
		fmt.Fprintf(s, "%q", w.Error())
	}
}

// Wrap wraps an error with additional context
// If err is nil, Wrap returns nil
// If err already has a stack trace, it preserves it
// Otherwise, it captures a new stack trace
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}

	// Check if error already has a stack trace
	if _, ok := err.(stackTracer); ok {
		return &withMessage{
			cause: err,
			msg:   message,
		}
	}

	// Add stack trace to standard errors
	return &wrappedError{
		cause: err,
		msg:   message,
		stack: captureStack(1),
	}
}

// Wrapf wraps an error with a formatted message
func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return Wrap(err, fmt.Sprintf(format, args...))
}

// Cause returns the root cause of an error
// It unwraps the error chain until it reaches the bottom
func Cause(err error) error {
	type causer interface {
		Unwrap() error
	}

	for err != nil {
		cause, ok := err.(causer)
		if !ok {
			break
		}
		next := cause.Unwrap()
		if next == nil {
			break
		}
		err = next
	}
	return err
}
