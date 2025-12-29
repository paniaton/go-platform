# Errors Package Examples

This directory contains practical examples demonstrating the errors package features.

## Running the Examples

```bash
cd examples/basic-errors
go run main.go
```

## What's Demonstrated

### Example 1: Basic Error Creation
- Creating errors with `errors.New()`
- Automatic stack trace capture

### Example 2: Error Wrapping
- Building error context chains with `Wrap()`
- Multi-level function call error propagation
- Preserving original error information

### Example 3: Stack Traces
- Printing errors with and without stack traces
- Using `%v` for simple messages
- Using `%+v` for detailed stack traces

### Example 4: Typed Errors
- ValidationError for input validation
- NotFoundError for missing resources
- ConflictError for resource conflicts
- InternalError for internal failures

### Example 5: Error Inspection
- Checking error types with `IsValidation()`, `IsNotFound()`, etc.
- Type checking through wrapped error chains
- Mapping errors to HTTP status codes

## Expected Output

The examples produce output demonstrating:

**Basic Error:**
```
Error: something went wrong
```

**Wrapped Errors:**
```
Error: failed to process order: order validation failed: insufficient inventory
```

**Stack Traces:**
```
Simple format (%v):
error with stack trace

Detailed format with stack trace (%+v):
error with stack trace
github.com/yourorg/go-platform/examples/basic-errors.createErrorWithStack
    /path/to/basic-errors/main.go:XX
github.com/yourorg/go-platform/examples/basic-errors.example3
    /path/to/basic-errors/main.go:XX
...
```

**Typed Errors:**
```
Validation Error: validation error: email is required
Not Found Error: not found: user 'nonexistent-user'
Conflict Error: conflict: user - email already exists
Internal Error: internal error: payment gateway unavailable
```

**Error Inspection:**
```
Error 1: operation failed: validation error: invalid input
  - Is Validation: true
  - Is Not Found: false
  - Is Conflict: false
  - Is Internal: false
  - HTTP Status: 400
```

## Key Takeaways

1. **Wrap errors** to add context at each layer
2. **Use typed errors** for common scenarios (validation, not found, etc.)
3. **Check types** anywhere in the error chain
4. **Print with `%+v`** for debugging with stack traces
5. **Print with `%v`** for production logging without stack traces

## Integration Patterns

### HTTP Handler
```go
func handleError(w http.ResponseWriter, err error) {
    var status int
    switch {
    case errors.IsValidation(err):
        status = http.StatusBadRequest
    case errors.IsNotFound(err):
        status = http.StatusNotFound
    case errors.IsConflict(err):
        status = http.StatusConflict
    default:
        status = http.StatusInternalServerError
        log.Printf("%+v", err)  // Log with stack trace
    }
    http.Error(w, err.Error(), status)
}
```

### Service Layer
```go
func (s *UserService) CreateUser(email string) error {
    if email == "" {
        return errors.NewValidation("email required", "email", email)
    }

    if err := s.repo.CreateUser(email); err != nil {
        return errors.Wrap(err, "failed to create user")
    }

    return nil
}
```

## Related Documentation

- [Errors Package Guide](../../docs/errors.md)
- [API Reference](../../pkg/errors/)
- [Architecture Overview](../../docs/architecture.md)

## Modifying the Examples

Feel free to modify `main.go` to experiment with:
- Different error types
- Multiple levels of wrapping
- Custom error messages
- Stack trace formatting
- Error type checking
