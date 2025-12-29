# Errors Package

Package errors provides rich error handling with stack traces, error wrapping, and typed errors for common scenarios.

This package extends Go's standard errors package with:

- Stack trace capture for debugging
- Error wrapping with context preservation
- Typed errors for validation, not found, conflict, and internal errors
- Compatibility with [errors.Is] and [errors.As]

## Basic Usage

```go
err := errors.New("something went wrong")
if err != nil {
    log.Printf("%+v", err)  // Print with stack trace
}
```

## Error Wrapping

Wrap errors to add context while preserving the original error:

```go
err := db.Query(...)
if err != nil {
    return errors.Wrap(err, "failed to query users")
}
```

## Formatted Wrapping

```go
err := api.Call(...)
if err != nil {
    return errors.Wrapf(err, "failed to call %s API", serviceName)
}
```

## Typed Errors

Use typed errors for common scenarios:

```go
// Validation errors
if email == "" {
    return errors.NewValidation("email is required", "email", email)
}

// Not found errors
if user == nil {
    return errors.NewNotFound("user", userID)
}

// Conflict errors
if exists {
    return errors.NewConflict("user", "email already exists")
}

// Internal errors
if dbErr != nil {
    return errors.NewInternal("database connection failed")
}
```

## Error Type Checking

Check error types anywhere in the error chain:

```go
if errors.IsValidation(err) {
    // Handle validation error
    return http.StatusBadRequest
}

if errors.IsNotFound(err) {
    return http.StatusNotFound
}
```

## Stack Traces

Errors created with [New] or [Wrap] automatically capture stack traces:

```go
err := errors.New("database error")
fmt.Printf("%+v", err)
// Output:
// database error
// main.connectDB
//     /path/to/file.go:42
// main.main
//     /path/to/file.go:18
```

## Getting Root Cause

Extract the original error from a wrapped chain:

```go
root := errors.Cause(err)
```

## Standard Library Compatibility

This package works seamlessly with Go's standard errors package:

```go
var validationErr *errors.ValidationError
if errors.As(err, &validationErr) {
    // Access ValidationError fields
    fmt.Println(validationErr.Field)
}

if errors.Is(err, sql.ErrNoRows) {
    // Handle specific error
}
```
