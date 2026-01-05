# Quickstart: JWT Authentication & Password Management

**Package**: `github.com/yourorg/go-platform/pkg/auth`
**Prerequisites**: Go 1.24+, Chi application builder (Feature 002)
**Time to Complete**: 15 minutes

## Installation

```bash
# The auth package is part of go-platform
# Install dependencies
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
```

## Basic Setup (5 minutes)

### Step 1: Generate Secret Key

```bash
# Generate a secure random secret (32+ bytes)
openssl rand -base64 32
# Example output: a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0
```

Store in environment variable:
```bash
export JWT_SECRET="your-generated-secret-here"
```

### Step 2: Create Authentication Endpoints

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

    // Protected routes
    app.Group("/api", func(r server.Router) {
        r.Use(auth.JWTMiddleware(secretKey))
        r.Get("/profile", profileHandler)
    })

    app.Start()
}
```

### Step 3: Implement Registration

```go
func registerHandler(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // 1. Validate password strength
    if err := auth.ValidatePasswordStrength(req.Password); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // 2. Hash password
    hash, err := auth.HashPassword(req.Password)
    if err != nil {
        http.Error(w, "Failed to hash password", http.StatusInternalServerError)
        return
    }

    // 3. Save user to database (your implementation)
    userID := saveUser(req.Email, hash) // You implement this

    // 4. Return success
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{
        "message": "User registered successfully",
        "user_id": userID,
    })
}
```

### Step 4: Implement Login

```go
func loginHandler(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // 1. Lookup user from database (your implementation)
    user, hash := getUserByEmail(req.Email) // You implement this
    if user == nil {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

    // 2. Validate password
    if err := auth.ValidatePassword(req.Password, hash); err != nil {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

    // 3. Generate JWT
    claims := &auth.Claims{
        Sub:   user.ID,
        Email: user.Email,
        Roles: user.Roles,
        Iat:   time.Now().Unix(),
        Exp:   time.Now().Add(15 * time.Minute).Unix(),
        Jti:   uuid.New().String(),
    }

    token, err := auth.GenerateToken(claims, secretKey)
    if err != nil {
        http.Error(w, "Failed to generate token", http.StatusInternalServerError)
        return
    }

    // 4. Return token
    json.NewEncoder(w).Encode(map[string]string{
        "access_token": token,
        "token_type":   "Bearer",
        "expires_in":   "900", // 15 minutes in seconds
    })
}
```

### Step 5: Implement Protected Route

```go
func profileHandler(w http.ResponseWriter, r *http.Request) {
    // Claims automatically extracted by middleware
    claims, err := auth.GetClaims(r.Context())
    if err != nil {
        // Shouldn't happen on protected routes
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Use claims for authorization
    json.NewEncoder(w).Encode(map[string]interface{}{
        "user_id": claims.Sub,
        "email":   claims.Email,
        "roles":   claims.Roles,
    })
}
```

### Step 6: Test Your API

```bash
# Register a user
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"SecureP@ss123"}'

# Login
TOKEN=$(curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"SecureP@ss123"}' \
  | jq -r '.access_token')

# Access protected route
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer $TOKEN"
```

✅ **Done!** You now have working JWT authentication.

---

## Advanced Features

### Token Refresh (10 minutes)

Add token refresh to extend user sessions without re-login:

```go
// Add refresh endpoint
app.Post("/refresh", refreshHandler)

func loginHandler(w http.ResponseWriter, r *http.Request) {
    // ... existing login code ...

    // Generate both access and refresh tokens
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

    // 1. Validate refresh token
    claims, err := auth.ValidateToken(req.RefreshToken, secretKey)
    if err != nil {
        http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
        return
    }

    // 2. Generate new access token
    newClaims := &auth.Claims{
        Sub:   claims.Sub,
        Email: claims.Email,
        Roles: claims.Roles,
        Iat:   time.Now().Unix(),
        Exp:   time.Now().Add(15 * time.Minute).Unix(),
        Jti:   uuid.New().String(),
    }

    newToken, _ := auth.GenerateToken(newClaims, secretKey)

    // 3. Optionally rotate refresh token
    newRefreshToken, _ := auth.GenerateRefreshToken(claims.Sub, secretKey)

    json.NewEncoder(w).Encode(map[string]string{
        "access_token":  newToken,
        "refresh_token": newRefreshToken,
        "token_type":    "Bearer",
        "expires_in":    "900",
    })
}
```

Test refresh:
```bash
# Use refresh token to get new access token
NEW_TOKEN=$(curl -X POST http://localhost:8080/refresh \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}" \
  | jq -r '.access_token')
```

---

### Role-Based Authorization

Use claims for role-based access control:

```go
func adminOnlyHandler(w http.ResponseWriter, r *http.Request) {
    claims, _ := auth.GetClaims(r.Context())

    // Check if user has admin role
    hasAdminRole := false
    for _, role := range claims.Roles {
        if role == "admin" {
            hasAdminRole = true
            break
        }
    }

    if !hasAdminRole {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }

    // Admin-only logic here
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Admin access granted",
    })
}

// Apply to routes
app.Group("/admin", func(r server.Router) {
    r.Use(auth.JWTMiddleware(secretKey))
    r.Get("/users", adminOnlyHandler)
})
```

Or create a reusable authorization middleware:

```go
func RequireRole(role string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims, _ := auth.GetClaims(r.Context())

            for _, r := range claims.Roles {
                if r == role {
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

---

## Common Patterns

### Database Integration Example (PostgreSQL)

```go
import (
    "database/sql"
    _ "github.com/lib/pq"
)

type User struct {
    ID           string
    Email        string
    PasswordHash string
    Roles        []string
}

func saveUser(email, passwordHash string) string {
    userID := uuid.New().String()

    _, err := db.Exec(`
        INSERT INTO users (id, email, password_hash, roles, created_at)
        VALUES ($1, $2, $3, $4, NOW())
    `, userID, email, passwordHash, pq.Array([]string{"user"}))

    if err != nil {
        log.Printf("Failed to save user: %v", err)
        return ""
    }

    return userID
}

func getUserByEmail(email string) (*User, string) {
    var user User
    err := db.QueryRow(`
        SELECT id, email, password_hash, roles
        FROM users
        WHERE email = $1
    `, email).Scan(&user.ID, &user.Email, &user.PasswordHash, pq.Array(&user.Roles))

    if err != nil {
        return nil, ""
    }

    return &user, user.PasswordHash
}
```

---

### Configuration Management

```go
type Config struct {
    JWTSecret          string        `env:"JWT_SECRET" required:"true"`
    AccessTokenTTL     time.Duration `env:"ACCESS_TOKEN_TTL" default:"15m"`
    RefreshTokenTTL    time.Duration `env:"REFRESH_TOKEN_TTL" default:"168h"` // 7 days
    BcryptCost         int           `env:"BCRYPT_COST" default:"12"`
}

func loadConfig() *Config {
    var cfg Config
    // Use your preferred config library (viper, envconfig, etc.)
    return &cfg
}
```

---

### Error Handling Best Practices

```go
// Custom error response structure
type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
}

func respondError(w http.ResponseWriter, status int, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(ErrorResponse{
        Error:   http.StatusText(status),
        Message: message,
    })
}

// Usage in handlers
func loginHandler(w http.ResponseWriter, r *http.Request) {
    // ... code ...

    if err := auth.ValidatePassword(req.Password, hash); err != nil {
        respondError(w, http.StatusUnauthorized, "Invalid email or password")
        return
    }

    // ... continue ...
}
```

---

### Testing Your Authentication

```go
package main_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/yourorg/go-platform/pkg/auth"
)

func TestRegistrationFlow(t *testing.T) {
    // Setup
    app := setupTestApp()

    // Register user
    body := `{"email":"test@example.com","password":"TestP@ss123"}`
    req := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
    w := httptest.NewRecorder()

    app.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Errorf("Expected 201, got %d", w.Code)
    }
}

func TestLoginAndAccess(t *testing.T) {
    app := setupTestApp()

    // Login
    loginBody := `{"email":"test@example.com","password":"TestP@ss123"}`
    req := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
    w := httptest.NewRecorder()
    app.ServeHTTP(w, req)

    var loginResp struct {
        AccessToken string `json:"access_token"`
    }
    json.NewDecoder(w.Body).Decode(&loginResp)

    // Access protected route
    req = httptest.NewRequest("GET", "/api/profile", nil)
    req.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)
    w = httptest.NewRecorder()

    app.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("Expected 200, got %d", w.Code)
    }
}
```

---

## Production Checklist

Before deploying to production:

- [ ] Secret key is cryptographically random (>= 32 bytes)
- [ ] Secret key stored securely (environment variable, secrets manager, not in code)
- [ ] HTTPS enabled (JWT tokens must not be transmitted over plain HTTP)
- [ ] Password validation enforced (call `ValidatePasswordStrength` before hashing)
- [ ] Database stores password hashes, never plaintext
- [ ] Token expiration times configured appropriately for your use case
- [ ] Refresh token rotation implemented (optional but recommended)
- [ ] Authentication failures logged for security monitoring
- [ ] Rate limiting on authentication endpoints (prevent brute force)
- [ ] CORS configured if frontend on different domain
- [ ] Error messages don't leak sensitive information
- [ ] Tests cover authentication flows

---

## Troubleshooting

### "Invalid token signature"
- **Cause**: Secret key mismatch between token generation and validation
- **Fix**: Ensure same secret key used for both operations

### "Token has expired"
- **Cause**: Access token TTL expired (default 15 minutes)
- **Fix**: Implement token refresh or extend TTL if appropriate

### "Password must contain at least one uppercase letter"
- **Cause**: Password doesn't meet strength requirements
- **Fix**: Inform user of requirements (see `ValidatePasswordStrength` errors)

### "Missing authorization token"
- **Cause**: Client didn't include Authorization header
- **Fix**: Ensure client sends `Authorization: Bearer <token>` header

### Performance Issues with Password Hashing
- **Cause**: Bcrypt cost factor too high for your hardware
- **Note**: Cost factor 12 is recommended; don't lower below 10 for security

---

## Next Steps

- **Read the full spec**: `specs/003-jwt-auth/spec.md`
- **Explore data model**: `specs/003-jwt-auth/data-model.md`
- **Review API contracts**: `specs/003-jwt-auth/contracts/public-api.md`
- **Check examples**: `examples/auth-demo/` (once implemented)
- **Review best practices**: `specs/003-jwt-auth/research.md`

---

## Support

For issues or questions:
1. Check the full documentation in `specs/003-jwt-auth/`
2. Review the public API contract for detailed function signatures
3. Refer to the research document for security best practices
4. See example application in `examples/auth-demo/`

**Remember**: This is a library package providing authentication primitives. You're responsible for:
- User storage and management
- Registration workflows
- Password reset flows (if needed)
- Token revocation/blacklisting (if needed)
- Rate limiting
- Account lockout policies
