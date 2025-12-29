package main

import (
	stderrors "errors"
	"fmt"
	"os"

	"github.com/yourorg/go-platform/pkg/errors"
)

func main() {
	fmt.Println("=== Basic Errors Examples ===\n")

	// Example 1: Basic error creation
	example1()

	// Example 2: Error wrapping
	example2()

	// Example 3: Stack traces
	example3()

	// Example 4: Typed errors
	example4()

	// Example 5: Error inspection
	example5()

	fmt.Println("\n=== Examples Complete ===")
}

// Example 1: Basic error creation
func example1() {
	fmt.Println("--- Example 1: Basic Error Creation ---")

	err := errors.New("something went wrong")
	fmt.Printf("Error: %s\n", err)
	fmt.Println()
}

// Example 2: Error wrapping
func example2() {
	fmt.Println("--- Example 2: Error Wrapping ---")

	// Simulate a function call chain
	err := processOrder("order-123")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		fmt.Println()
	}
}

func processOrder(orderID string) error {
	err := validateOrder(orderID)
	if err != nil {
		return errors.Wrap(err, "failed to process order")
	}
	return nil
}

func validateOrder(orderID string) error {
	err := checkInventory(orderID)
	if err != nil {
		return errors.Wrap(err, "order validation failed")
	}
	return nil
}

func checkInventory(orderID string) error {
	// Simulate an error
	return errors.New("insufficient inventory")
}

// Example 3: Stack traces
func example3() {
	fmt.Println("--- Example 3: Stack Traces ---")

	err := createErrorWithStack()

	fmt.Println("Simple format (%v):")
	fmt.Printf("%v\n\n", err)

	fmt.Println("Detailed format with stack trace (%+v):")
	fmt.Printf("%+v\n\n", err)
}

func createErrorWithStack() error {
	return errors.New("error with stack trace")
}

// Example 4: Typed errors
func example4() {
	fmt.Println("--- Example 4: Typed Errors ---")

	// Validation error
	err1 := validateEmail("")
	if err1 != nil {
		fmt.Printf("Validation Error: %v\n", err1)
	}

	// Not found error
	err2 := getUser("nonexistent-user")
	if err2 != nil {
		fmt.Printf("Not Found Error: %v\n", err2)
	}

	// Conflict error
	err3 := createUser("existing@example.com")
	if err3 != nil {
		fmt.Printf("Conflict Error: %v\n", err3)
	}

	// Internal error
	err4 := processPayment()
	if err4 != nil {
		fmt.Printf("Internal Error: %v\n", err4)
	}

	fmt.Println()
}

func validateEmail(email string) error {
	if email == "" {
		return errors.NewValidation("email is required", "email", email)
	}
	return nil
}

func getUser(userID string) error {
	// Simulate user not found
	return errors.NewNotFound("user", userID)
}

func createUser(email string) error {
	// Simulate duplicate email
	if email == "existing@example.com" {
		return errors.NewConflict("user", "email already exists")
	}
	return nil
}

func processPayment() error {
	// Simulate internal error
	return errors.NewInternal("payment gateway unavailable")
}

// Example 5: Error inspection
func example5() {
	fmt.Println("--- Example 5: Error Inspection ---")

	// Create different error types and wrap them
	testErrors := []error{
		errors.Wrap(
			errors.NewValidation("invalid input", "field", "value"),
			"operation failed",
		),
		errors.Wrap(
			errors.NewNotFound("resource", "123"),
			"lookup failed",
		),
		errors.Wrap(
			errors.NewConflict("item", "duplicate"),
			"creation failed",
		),
		errors.Wrap(
			errors.NewInternal("database error"),
			"processing failed",
		),
	}

	for i, err := range testErrors {
		fmt.Printf("Error %d: %v\n", i+1, err)
		fmt.Printf("  - Is Validation: %v\n", errors.IsValidation(err))
		fmt.Printf("  - Is Not Found: %v\n", errors.IsNotFound(err))
		fmt.Printf("  - Is Conflict: %v\n", errors.IsConflict(err))
		fmt.Printf("  - Is Internal: %v\n", errors.IsInternal(err))

		// Get HTTP status code
		status := getHTTPStatus(err)
		fmt.Printf("  - HTTP Status: %d\n", status)
		fmt.Println()
	}
}

func getHTTPStatus(err error) int {
	switch {
	case errors.IsValidation(err):
		return 400 // Bad Request
	case errors.IsNotFound(err):
		return 404 // Not Found
	case errors.IsConflict(err):
		return 409 // Conflict
	case errors.IsInternal(err):
		return 500 // Internal Server Error
	default:
		return 500
	}
}

// Additional example: Error cause extraction
func exampleCause() {
	fmt.Println("--- Example: Error Cause Extraction ---")

	root := errors.New("root cause")
	level1 := errors.Wrap(root, "level 1")
	level2 := errors.Wrap(level1, "level 2")
	level3 := errors.Wrap(level2, "level 3")

	fmt.Printf("Full error: %v\n", level3)
	fmt.Printf("Root cause: %v\n", errors.Cause(level3))
	fmt.Println()
}

// Example: Integration with standard errors
func exampleStandardErrors() {
	fmt.Println("--- Example: Standard Errors Integration ---")

	// Wrap standard library error
	stdErr := os.ErrNotExist
	wrapped := errors.Wrap(stdErr, "failed to open file")

	fmt.Printf("Wrapped error: %v\n", wrapped)
	fmt.Printf("Is os.ErrNotExist: %v\n", stderrors.Is(wrapped, os.ErrNotExist))
	fmt.Println()
}
