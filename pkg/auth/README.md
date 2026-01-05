# Authentication Package

JWT-based authentication and password management for Go applications.

## Features

- **Secure Password Hashing**: Bcrypt with cost factor 12
- **JWT Token Generation**: HS256-signed tokens with customizable claims
- **Chi Middleware**: Automatic JWT validation for protected routes
- **Token Refresh**: Long-lived refresh tokens for extended sessions
- **Stateless Design**: No token storage required

## Installation

```bash
go get github.com/yourorg/go-platform/pkg/auth
```

## Quick Start

### 1. Password Hashing

```go
import "github.com/yourorg/go-platform/pkg/auth"

// Hash password during registration
hash, err := auth.HashPassword("SecureP@ssw0rd123")
if err != nil {
    // Handle error
}
// Store hash in database

// Validate password during login
err = auth.ValidatePassword(userInput, storedHash)
if err != nil {
    // Invalid password
}
```

### 2. JWT Token Generation

```go
claims := &auth.Claims{
    Sub:   userID,
    Email: userEmail,
    Roles: []string{"user"},
    Iat:   time.Now().Unix(),
    Exp:   time.Now().Add(15 * time.Minute).Unix(),
    Jti:   uuid.New().String(),
}

token, err := auth.GenerateToken(claims, secretKey)
if err != nil {
    // Handle error
}
// Return token to client
```

### 3. Protect Routes with Middleware

```go
import (
    "github.com/yourorg/go-platform/pkg/auth"
    "github.com/yourorg/go-platform/pkg/server"
)

app, _ := server.NewApplication()
secretKey := []byte(os.Getenv("JWT_SECRET"))

// Protected routes
app.Group("/api", func(r server.Router) {
    r.Use(auth.JWTMiddleware(secretKey))
    r.Get("/profile", profileHandler)
})
```

### 4. Access Claims in Handlers

```go
func profileHandler(w http.ResponseWriter, r *http.Request) {
    claims, err := auth.GetClaims(r.Context())
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Use claims.Sub, claims.Email, claims.Roles
}
```

## Complete Authentication Flow

```go
package main

import (
    "encoding/json"
    "net/http"
    "os"
    "time"

    "github.com/google/uuid"
    "github.com/yourorg/go-platform/pkg/auth"
    "github.com/yourorg/go-platform/pkg/server"
)

var secretKey = []byte(os.Getenv("JWT_SECRET"))

func main() {
    app, _ := server.NewApplication(server.WithPort(":8080"))

    // Public routes
    app.Post("/register", registerHandler)
    app.Post("/login", loginHandler)
    app.Post("/refresh", refreshHandler)

    // Protected routes
    app.Group("/api", func(r server.Router) {
        r.Use(auth.JWTMiddleware(secretKey))
        r.Get("/profile", profileHandler)
    })

    app.Start()
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // Validate password strength
    if err := auth.ValidatePasswordStrength(req.Password); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Hash password
    hash, err := auth.HashPassword(req.Password)
    if err != nil {
        http.Error(w, "Failed to hash password", http.StatusInternalServerError)
        return
    }

    // Save user (your implementation)
    userID := saveUser(req.Email, hash)

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{
        "message": "User registered successfully",
        "user_id": userID,
    })
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // Get user from database (your implementation)
    user, hash := getUserByEmail(req.Email)
    if user == nil {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

    // Validate password
    if err := auth.ValidatePassword(req.Password, hash); err != nil {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

    // Generate tokens
    claims := &auth.Claims{
        Sub:   user.ID,
        Email: user.Email,
        Roles: user.Roles,
        Iat:   time.Now().Unix(),
        Exp:   time.Now().Add(15 * time.Minute).Unix(),
        Jti:   uuid.New().String(),
    }

    accessToken, _ := auth.GenerateToken(claims, secretKey)
    refreshToken, _ := auth.GenerateRefreshToken(user.ID, secretKey)

    json.NewEncoder(w).Encode(map[string]string{
        "access_token":  accessToken,
        "refresh_token": refreshToken,
        "token_type":    "Bearer",
        "expires_in":    "900",
    })
}

func refreshHandler(w http.ResponseWriter, r *http.Request) {
    var req struct {
        RefreshToken string `json:"refresh_token"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // Validate refresh token
    claims, err := auth.ValidateToken(req.RefreshToken, secretKey)
    if err != nil {
        http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
        return
    }

    // Generate new access token
    newClaims := &auth.Claims{
        Sub:   claims.Sub,
        Email: claims.Email,
        Roles: claims.Roles,
        Iat:   time.Now().Unix(),
        Exp:   time.Now().Add(15 * time.Minute).Unix(),
        Jti:   uuid.New().String(),
    }

    newToken, _ := auth.GenerateToken(newClaims, secretKey)

    json.NewEncoder(w).Encode(map[string]string{
        "access_token": newToken,
        "token_type":   "Bearer",
        "expires_in":   "900",
    })
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
    claims, _ := auth.GetClaims(r.Context())

    json.NewEncoder(w).Encode(map[string]interface{}{
        "user_id": claims.Sub,
        "email":   claims.Email,
        "roles":   claims.Roles,
    })
}
```

## Role-Based Authorization

```go
func RequireRole(role string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims, _ := auth.GetClaims(r.Context())

            for _, userRole := range claims.Roles {
                if userRole == role {
                    next.ServeHTTP(w, r)
                    return
                }
            }

            http.Error(w, "Forbidden", http.StatusForbidden)
        })
    }
}

// Usage
app.Group("/admin", func(r server.Router) {
    r.Use(auth.JWTMiddleware(secretKey))
    r.Use(RequireRole("admin"))
    r.Get("/users", listUsersHandler)
})
```

## Security Best Practices

### ✅ Do:
- Store secret keys securely (environment variables, secrets manager)
- Use HTTPS in production
- Implement token refresh for better UX
- Log authentication failures
- Validate password strength before hashing
- Use unique JWT IDs (jti) to prevent replay attacks

### ❌ Don't:
- Store passwords in plain text
- Log tokens or secret keys
- Share secret keys between environments
- Use predictable secret keys
- Store sensitive PII in JWT claims

## Configuration

```go
// Recommended settings
const (
    AccessTokenTTL  = 15 * time.Minute
    RefreshTokenTTL = 7 * 24 * time.Hour
    BcryptCost      = 12
    MinSecretKeyLen = 32 // bytes (256 bits)
)
```

## Error Handling

```go
import "errors"

err := auth.ValidatePassword(password, hash)
if errors.Is(err, auth.ErrInvalidPassword) {
    // Incorrect password
}

_, err := auth.ValidateToken(token, secretKey)
if errors.Is(err, auth.ErrExpiredToken) {
    // Token expired - use refresh token
}
```

## Testing

```go
import "github.com/yourorg/go-platform/pkg/auth"

func TestAuthentication(t *testing.T) {
    secretKey := []byte(auth.TestSecretKey)
    claims := auth.NewTestClaims("user123")

    token, err := auth.GenerateToken(claims, secretKey)
    // ... test logic
}
```

## Performance

Benchmarks on Apple M3:
- Password hashing: ~409ms (bcrypt cost 12)
- JWT generation: ~3.3µs
- JWT validation: ~5.6µs
- Middleware overhead: ~6.8µs

## Documentation

- [Quickstart Guide](../../specs/003-jwt-auth/quickstart.md)
- [API Reference](../../specs/003-jwt-auth/contracts/public-api.md)
- [Data Model](../../specs/003-jwt-auth/data-model.md)
- [Example Application](../../examples/auth-demo/)

## License

Part of the go-platform project.
