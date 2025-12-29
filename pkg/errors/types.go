package errors

import (
	"errors"
	"fmt"
)

// ValidationError represents a validation error with field-level detail
type ValidationError struct {
	Message string
	Field   string
	Value   interface{}
	stack   StackTrace
}

// Error returns the error message
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s", e.Message)
}

// StackTrace returns the stack trace
func (e *ValidationError) StackTrace() StackTrace {
	return e.stack
}

// Format implements fmt.Formatter
func (e *ValidationError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "validation error: %s", e.Message)
			e.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		fmt.Fprintf(s, "%s", e.Error())
	}
}

// NewValidation creates a new validation error with stack trace
func NewValidation(message, field string, value interface{}) error {
	return &ValidationError{
		Message: message,
		Field:   field,
		Value:   value,
		stack:   captureStack(1),
	}
}

// IsValidation checks if an error is a validation error anywhere in the chain
func IsValidation(err error) bool {
	if err == nil {
		return false
	}
	var ve *ValidationError
	return errors.As(err, &ve)
}

// NotFoundError represents a resource not found error
type NotFoundError struct {
	Resource string
	ID       string
	stack    StackTrace
}

// Error returns the error message
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("not found: %s '%s'", e.Resource, e.ID)
}

// StackTrace returns the stack trace
func (e *NotFoundError) StackTrace() StackTrace {
	return e.stack
}

// Format implements fmt.Formatter
func (e *NotFoundError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "not found: %s '%s'", e.Resource, e.ID)
			e.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		fmt.Fprintf(s, "%s", e.Error())
	}
}

// NewNotFound creates a new not found error with stack trace
func NewNotFound(resource, id string) error {
	return &NotFoundError{
		Resource: resource,
		ID:       id,
		stack:    captureStack(1),
	}
}

// IsNotFound checks if an error is a not found error anywhere in the chain
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var nf *NotFoundError
	return errors.As(err, &nf)
}

// ConflictError represents a resource conflict error (e.g., duplicate key)
type ConflictError struct {
	Resource string
	Reason   string
	stack    StackTrace
}

// Error returns the error message
func (e *ConflictError) Error() string {
	return fmt.Sprintf("conflict: %s - %s", e.Resource, e.Reason)
}

// StackTrace returns the stack trace
func (e *ConflictError) StackTrace() StackTrace {
	return e.stack
}

// Format implements fmt.Formatter
func (e *ConflictError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "conflict: %s - %s", e.Resource, e.Reason)
			e.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		fmt.Fprintf(s, "%s", e.Error())
	}
}

// NewConflict creates a new conflict error with stack trace
func NewConflict(resource, reason string) error {
	return &ConflictError{
		Resource: resource,
		Reason:   reason,
		stack:    captureStack(1),
	}
}

// IsConflict checks if an error is a conflict error anywhere in the chain
func IsConflict(err error) bool {
	if err == nil {
		return false
	}
	var ce *ConflictError
	return errors.As(err, &ce)
}

// InternalError represents an internal server error
type InternalError struct {
	Message string
	stack   StackTrace
}

// Error returns the error message
func (e *InternalError) Error() string {
	return fmt.Sprintf("internal error: %s", e.Message)
}

// StackTrace returns the stack trace
func (e *InternalError) StackTrace() StackTrace {
	return e.stack
}

// Format implements fmt.Formatter
func (e *InternalError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "internal error: %s", e.Message)
			e.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		fmt.Fprintf(s, "%s", e.Error())
	}
}

// NewInternal creates a new internal error with stack trace
func NewInternal(message string) error {
	return &InternalError{
		Message: message,
		stack:   captureStack(1),
	}
}

// IsInternal checks if an error is an internal error anywhere in the chain
func IsInternal(err error) bool {
	if err == nil {
		return false
	}
	var ie *InternalError
	return errors.As(err, &ie)
}
