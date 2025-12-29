# HTTP Utils Package

Package httputils provides HTTP client utilities, request/response helpers, and middleware for building HTTP services and clients.

The package includes:

- HTTP client with automatic retries and timeouts
- Request builders with fluent API
- Response helpers for JSON encoding/decoding
- Common middleware (logging, recovery, CORS, timeout)
- Middleware chaining utilities

## HTTP Client with Retries

Create an HTTP client with automatic retry logic:

```go
client := httputils.NewClient(httputils.ClientConfig{
    Timeout:    30 * time.Second,
    MaxRetries: 3,
    RetryDelay: time.Second,
})

req, _ := http.NewRequest("GET", "https://api.example.com/users", nil)
resp, err := client.Do(req)
```

The client automatically retries on **5xx errors** and **network failures**.

## Request Builders

Build requests with a fluent API:

```go
req, _ := httputils.NewRequest("GET", "https://api.example.com/users", nil)
req = httputils.WithBearerToken(req, "token123")
req = httputils.WithQuery(req, "page", "1")
req = httputils.WithQuery(req, "limit", "10")
```

For JSON requests:

```go
payload := map[string]string{"name": "John"}
req, _ := httputils.NewJSONRequest("POST", "https://api.example.com/users", payload)
```

## Response Helpers

Decode JSON responses:

```go
type User struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

var user User
err := httputils.DecodeJSON(resp, &user)
```

Check response status:

```go
if err := httputils.CheckStatus(resp); err != nil {
    // Handle non-2xx response
}
```

Write JSON responses:

```go
httputils.WriteJSON(w, http.StatusOK, map[string]string{
    "message": "success",
})
```

## Middleware

Chain middleware together:

```go
handler := http.HandlerFunc(myHandler)
wrapped := httputils.Chain(
    handler,
    httputils.LoggingMiddleware,
    httputils.RecoveryMiddleware,
    httputils.CORSMiddleware,
)

http.ListenAndServe(":8080", wrapped)
```

Individual middleware:

```go
// Log all requests
handler = httputils.LoggingMiddleware(handler)

// Recover from panics
handler = httputils.RecoveryMiddleware(handler)

// Add CORS headers
handler = httputils.CORSMiddleware(handler)

// Add request timeout
handler = httputils.TimeoutMiddleware(handler, 5000) // 5 seconds
```

## Performance

All utilities are designed for production use with minimal overhead:

- Client retries use exponential backoff
- Request builders reuse buffers
- Middleware adds ~1-2μs per request
