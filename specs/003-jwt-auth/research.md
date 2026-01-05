# JWT Authentication in Go - Research Document

**Date**: 2026-01-04
**Purpose**: Document best practices, decisions, and rationale for JWT authentication implementation in go-platform library

---

## 1. golang-jwt/jwt Library Best Practices

### Decision: Use golang-jwt/jwt v5

**Rationale**:
- Most widely adopted JWT library in Go ecosystem (imported by 12,500+ packages)
- Production-ready with active maintenance
- Comprehensive feature set for token creation, validation, and claims management
- Strong community support and extensive documentation

**Version Recommendation**: v5+ (latest stable)

### Algorithm Selection: HS256 vs RS256

#### Decision: Provide both, recommend RS256 for production

**HS256 (HMAC-SHA256) - Symmetric Signing**

**When to use**:
- Single-server applications
- Internal microservices with centralized auth service
- Development/testing environments
- Simple architectures where secret sharing is manageable

**Advantages**:
- Faster performance (symmetric operations)
- Simpler key management (single shared secret)
- Smaller token size

**Disadvantages**:
- Shared secret must be distributed to all verifying services
- Any service that can verify can also create tokens
- Secret rotation requires coordinated updates across all services
- Higher security risk if any service is compromised

**RS256 (RSA-SHA256) - Asymmetric Signing**

**When to use** (RECOMMENDED):
- Distributed systems with multiple services
- Public API authentication
- Third-party integrations
- Microservices architectures
- Production environments requiring enhanced security

**Advantages**:
- Only auth service needs private key (signing)
- All services can verify with public key
- Better separation of concerns
- Easier key rotation (public key distribution is safe)
- Compromised service cannot forge tokens

**Disadvantages**:
- Slower performance (asymmetric operations)
- More complex key management
- Larger token size

**Alternative Considerations**:
- **ES256 (ECDSA)**: Excellent security with smaller key sizes, good performance, recommended for modern systems
- **EdDSA**: Newest algorithm, quantum-resistant properties, excellent performance, best for future-proofing

### Claims Validation Patterns

#### Decision: Validate all standard claims with sensible defaults

**Critical Claims to Always Validate**:

1. **Expiration (exp)**:
   - REQUIRED: Reject expired tokens
   - Use `jwt.WithExpirationRequired()` option
   - Verify current time is before expiration

2. **Issued At (iat)**:
   - RECOMMENDED: Prevent token replay attacks
   - Verify token was not issued in the future
   - Use `jwt.WithIssuedAt()` option

3. **Not Before (nbf)**:
   - RECOMMENDED: Prevent premature token usage
   - Verify current time is after nbf claim
   - Use `jwt.WithNotBefore()` option

4. **Issuer (iss)**:
   - RECOMMENDED: Verify token source
   - Validate against expected issuer value
   - Use `jwt.WithIssuer()` option

5. **Audience (aud)**:
   - RECOMMENDED: Verify intended recipient
   - Validate token is meant for your service
   - Use `jwt.WithAudience()` option

**Implementation Pattern**:

```go
// Example validation with golang-jwt/jwt/v5
token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
    // Verify signing algorithm
    if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
        return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
    }
    return publicKey, nil
},
    jwt.WithExpirationRequired(),
    jwt.WithIssuedAt(),
    jwt.WithIssuer("your-issuer"),
    jwt.WithAudience("your-audience"),
)
```

### Token Parsing Security Considerations

#### Decision: Implement defense-in-depth validation strategy

**Critical Security Measures**:

1. **Algorithm Verification**:
   - ALWAYS verify the algorithm in the parsing function
   - Prevent algorithm confusion attacks (e.g., RS256 → HS256)
   - Use type assertions to verify expected signing method

   ```go
   // BAD - vulnerable to algorithm confusion
   func(token *jwt.Token) (interface{}, error) {
       return key, nil
   }

   // GOOD - explicitly verify algorithm
   func(token *jwt.Token) (interface{}, error) {
       if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
           return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
       }
       return publicKey, nil
   }
   ```

2. **JWKS Support** (when applicable):
   - Use JSON Web Key Sets for automatic key rotation
   - Fetch correct public key by `kid` (Key ID) header
   - Implement caching to avoid repeated fetches
   - Consider libraries like `github.com/MicahParks/keyfunc` for JWKS support

3. **Token Length Limits**:
   - Implement maximum token size (e.g., 8KB)
   - Prevent DoS attacks via extremely large tokens

4. **Strict JSON Parsing**:
   - Use strict JSON decoding
   - Reject malformed tokens early
   - Avoid custom parsing logic

**Alternatives Considered**:
- Custom JWT implementation: Rejected due to security complexity and maintenance burden
- Alternative libraries (kataras/jwt, gbrlsnchs/jwt): golang-jwt/jwt is more mature and widely adopted

---

## 2. Bcrypt Cost Factor Recommendations

### Decision: Use cost factor 12-13 (2025), plan for 13-14 (2026)

**Industry Standard (2025)**:
- **Minimum (OWASP)**: Cost factor 10
- **Recommended (Current)**: Cost factor 12-13
- **Target (2026)**: Cost factor 13-14
- **Maximum Practical**: Cost factor 14-15 (depending on hardware)

**Rationale**:

OWASP 2025 guidelines recommend a work factor of 10 or more for bcrypt, but industry best practices suggest higher values to account for increased computing power.

**Performance vs Security Tradeoffs**:

| Cost Factor | Computation Time | Security Level | Use Case |
|-------------|-----------------|----------------|----------|
| 10 | ~50-100ms | Minimum acceptable | Legacy systems, high-volume APIs |
| 11 | ~100-150ms | Below recommended | Resource-constrained environments |
| 12 | ~150-250ms | Good for 2025 | Current production standard |
| 13 | ~250-500ms | Better for 2025-2026 | Recommended for new systems |
| 14 | ~500-1000ms | Future-proof | High-security applications |
| 15+ | >1000ms | Maximum security | Rarely practical for web applications |

**OWASP Guidance**:
- "Tune the cost so that the function runs as slow as possible without affecting users' experience"
- "Less than a second" as a rule of thumb for processing time
- Annual review and increase recommended as hardware improves

**Implementation Recommendation**:

```go
const (
    // BcryptCost is the cost factor for bcrypt password hashing
    // Current recommendation: 12-13 for 2025
    // Should be reviewed annually and increased as hardware improves
    BcryptCost = 12

    // BcryptMaxCost defines the maximum acceptable cost factor
    // Used for validation when importing hashes from external sources
    BcryptMaxCost = 14
)

// HashPassword hashes a password using bcrypt with recommended cost
func HashPassword(password string) (string, error) {
    // bcrypt automatically handles constant-time comparison
    hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
    if err != nil {
        return "", fmt.Errorf("failed to hash password: %w", err)
    }
    return string(hash), nil
}
```

**Cost Factor Progression Plan**:
- 2025: Cost factor 12-13
- 2026: Cost factor 13-14
- 2027+: Annual review based on hardware benchmarks
- Target: ~250-500ms on production hardware

**Alternative Algorithms Considered**:

While bcrypt remains secure and widely supported, OWASP now recommends modern alternatives for new systems:

1. **Argon2** (RECOMMENDED by OWASP for new systems):
   - Winner of Password Hashing Competition (2015)
   - More configurable (memory cost, time cost, parallelism)
   - Better resistance to GPU/ASIC attacks
   - Go library: `golang.org/x/crypto/argon2`

2. **scrypt**:
   - Good memory-hard properties
   - Slower than bcrypt but more resistant to hardware attacks
   - Go library: `golang.org/x/crypto/scrypt`

3. **PBKDF2-HMAC-SHA-512**:
   - NIST-approved standard
   - Widely supported but less resistant to hardware attacks
   - Go library: `golang.org/x/crypto/pbkdf2`

**Decision**:
- Use bcrypt for compatibility and simplicity in library package
- Document Argon2 as recommended alternative for new applications
- Provide interface to allow users to plug in alternative hashers
- Consider bcrypt as legacy-compatible option with clear upgrade path

---

## 3. JWT Middleware Patterns in Go

### Context Key Patterns

#### Decision: Use unexported struct types for context keys

**Recommended Pattern**:

```go
package auth

// contextKey is an unexported type for context keys to prevent collisions
type contextKey struct {
    name string
}

var (
    // userIDKey is the context key for storing user ID
    userIDKey = &contextKey{"userID"}

    // claimsKey is the context key for storing validated JWT claims
    claimsKey = &contextKey{"claims"}

    // tokenKey is the context key for storing the raw token string
    tokenKey = &contextKey{"token"}
)

// SetUserID stores the user ID in the request context
func SetUserID(ctx context.Context, userID string) context.Context {
    return context.WithValue(ctx, userIDKey, userID)
}

// GetUserID retrieves the user ID from the request context
func GetUserID(ctx context.Context) (string, bool) {
    userID, ok := ctx.Value(userIDKey).(string)
    return userID, ok
}
```

**Rationale**:
- Unexported types prevent external packages from creating conflicting keys
- Using struct pointers ensures unique identity (comparison by pointer address)
- Type-safe accessor functions prevent type assertion errors
- Follows Go standard library patterns (e.g., `context.Context` usage)

**Alternatives Considered**:

1. **String keys**:
   ```go
   const UserIDKey = "userID" // BAD - can collide
   ```
   - REJECTED: High collision risk, not type-safe

2. **Exported struct types**:
   ```go
   type ContextKey struct{} // BAD - can be instantiated externally
   ```
   - REJECTED: Can be created by external packages

3. **int/enum keys**:
   ```go
   const UserIDKey = 1 // BAD - can collide
   ```
   - REJECTED: Even higher collision risk than strings

**Examples from Popular Libraries**:

1. **Auth0 go-jwt-middleware**: Uses `jwtmiddleware.ContextKey{}`
2. **go-chi/jwtauth**: Uses `jwtauth.TokenCtxKey` and `jwtauth.ErrorCtxKey`
3. **Custom implementations**: Often use unexported `contextKey` string type

### Error Handling in Middleware

#### Decision: Return errors through context and provide error handler callback

**Pattern**:

```go
// JWTMiddleware validates JWT tokens and stores claims in context
func JWTMiddleware(config *Config) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract token from request
            token, err := extractToken(r)
            if err != nil {
                handleAuthError(w, r, config.ErrorHandler, err)
                return
            }

            // Validate token
            claims, err := validateToken(token, config)
            if err != nil {
                handleAuthError(w, r, config.ErrorHandler, err)
                return
            }

            // Store claims in context
            ctx := context.WithValue(r.Context(), claimsKey, claims)
            ctx = context.WithValue(ctx, userIDKey, claims.Subject)

            // Continue to next handler
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// handleAuthError calls custom error handler or returns default error
func handleAuthError(w http.ResponseWriter, r *http.Request, handler ErrorHandler, err error) {
    if handler != nil {
        handler(w, r, err)
        return
    }

    // Default error response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusUnauthorized)
    json.NewEncoder(w).Encode(map[string]string{
        "error": "unauthorized",
        "message": "Invalid or missing authentication token",
    })
}

// ErrorHandler is a function that handles authentication errors
type ErrorHandler func(http.ResponseWriter, *http.Request, error)
```

**Error Handling Strategies**:

1. **Immediate Response** (RECOMMENDED for auth middleware):
   - Stop middleware chain immediately on auth failure
   - Return 401 Unauthorized response
   - Log error details for monitoring

2. **Error in Context** (for optional auth):
   - Store error in context, continue chain
   - Allow handler to decide how to handle missing auth
   - Useful for routes that support both authenticated and anonymous users

3. **Custom Error Handler**:
   - Allow library users to provide custom error handling
   - Enable custom logging, metrics, error formatting
   - Maintain flexibility for different use cases

**Best Practices**:
- Return specific HTTP status codes (401 for auth failures, 403 for insufficient permissions)
- Never leak token validation details in error messages
- Log detailed errors server-side, return generic messages to clients
- Use error wrapping for better debugging: `fmt.Errorf("validate token: %w", err)`

### Integration with Chi Router Middleware Chain

#### Decision: Follow standard Chi middleware conventions

**Implementation**:

```go
import (
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
)

func SetupRouter(config *AuthConfig) *chi.Mux {
    r := chi.NewRouter()

    // Standard Chi middleware (order matters)
    r.Use(middleware.RequestID)      // Generate request ID
    r.Use(middleware.RealIP)         // Set RemoteAddr from X-Real-IP or X-Forwarded-For
    r.Use(middleware.Logger)         // Log requests
    r.Use(middleware.Recoverer)      // Recover from panics

    // Public routes (no auth required)
    r.Group(func(r chi.Router) {
        r.Post("/login", LoginHandler)
        r.Post("/register", RegisterHandler)
    })

    // Protected routes (JWT required)
    r.Group(func(r chi.Router) {
        r.Use(JWTMiddleware(config))  // Apply JWT middleware
        r.Get("/profile", ProfileHandler)
        r.Put("/profile", UpdateProfileHandler)
    })

    // Admin routes (JWT + admin role required)
    r.Group(func(r chi.Router) {
        r.Use(JWTMiddleware(config))
        r.Use(RequireRole("admin"))
        r.Get("/admin/users", ListUsersHandler)
    })

    return r
}
```

**Chi Middleware Best Practices**:

1. **Middleware Order Matters**:
   - Request ID → Real IP → Logger → Recoverer → CORS → Auth
   - Place logging before auth to log failed auth attempts
   - Place recoverer early to catch panics in later middleware

2. **Use Router Groups**:
   - Separate public and protected routes
   - Apply middleware only where needed
   - Improves performance and clarity

3. **Composable Middleware**:
   - Create small, focused middleware functions
   - Combine them for complex auth requirements
   - Example: `JWTMiddleware` + `RequireRole` + `RequirePermission`

4. **Context Propagation**:
   - Always use `r.WithContext(ctx)` when modifying context
   - Chi automatically propagates context through middleware chain

**Example Middleware Composition**:

```go
// RequireRole creates middleware that checks for a specific role
func RequireRole(role string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims, ok := GetClaims(r.Context())
            if !ok {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            if !claims.HasRole(role) {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

---

## 4. Security Best Practices

### Token Expiration Strategies

#### Decision: Implement dual-token pattern with short-lived access tokens and refresh tokens

**Access Tokens**:
- **Expiration**: 15-30 minutes (RECOMMENDED: 15 minutes)
- **Purpose**: Authenticate API requests
- **Storage**: Memory, HttpOnly cookie, or Authorization header
- **Refresh**: Via refresh token when expired

**Refresh Tokens**:
- **Expiration**: 7-14 days (RECOMMENDED: 7 days)
- **Purpose**: Obtain new access tokens
- **Storage**: HttpOnly, Secure, SameSite=Strict cookie
- **Rotation**: Issue new refresh token on each use (RECOMMENDED)

**Rationale**:

Short access token lifetimes limit the window of opportunity for token misuse. If an access token is stolen, it becomes useless within 15-30 minutes. Refresh tokens enable longer sessions without compromising security.

**Implementation Strategy**:

```go
const (
    AccessTokenExpiry  = 15 * time.Minute
    RefreshTokenExpiry = 7 * 24 * time.Hour
)

type TokenPair struct {
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    ExpiresIn    int       `json:"expires_in"` // seconds until access token expires
}

// GenerateTokenPair creates both access and refresh tokens
func GenerateTokenPair(userID string) (*TokenPair, error) {
    // Generate access token
    accessToken, err := generateAccessToken(userID, AccessTokenExpiry)
    if err != nil {
        return nil, fmt.Errorf("generate access token: %w", err)
    }

    // Generate refresh token with unique ID
    refreshToken, err := generateRefreshToken(userID, RefreshTokenExpiry)
    if err != nil {
        return nil, fmt.Errorf("generate refresh token: %w", err)
    }

    // Store refresh token hash in database
    if err := storeRefreshToken(userID, refreshToken); err != nil {
        return nil, fmt.Errorf("store refresh token: %w", err)
    }

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int(AccessTokenExpiry.Seconds()),
    }, nil
}
```

**Refresh Token Rotation** (RECOMMENDED):

```go
// RefreshAccessToken validates refresh token and issues new token pair
func RefreshAccessToken(refreshToken string) (*TokenPair, error) {
    // Validate refresh token
    claims, err := validateRefreshToken(refreshToken)
    if err != nil {
        return nil, fmt.Errorf("invalid refresh token: %w", err)
    }

    // Verify refresh token exists in database (prevent replay)
    valid, err := verifyRefreshTokenInDB(claims.Subject, refreshToken)
    if err != nil || !valid {
        // Revoke all tokens for this user (possible token theft)
        revokeAllTokens(claims.Subject)
        return nil, fmt.Errorf("refresh token not found or invalid")
    }

    // Invalidate old refresh token
    revokeRefreshToken(refreshToken)

    // Generate new token pair
    return GenerateTokenPair(claims.Subject)
}
```

**Benefits of Refresh Token Rotation**:
- Stolen old tokens become useless after next refresh
- Detects token theft (if both client and attacker try to use same token)
- Enables automatic revocation of all sessions on suspicious activity

### Constant-Time Password Comparison

#### Decision: Rely on bcrypt's built-in constant-time comparison

**Rationale**:

bcrypt's `CompareHashAndPassword` function internally uses `subtle.ConstantTimeCompare` to prevent timing attacks. No additional constant-time comparison is needed when using bcrypt.

**Implementation**:

```go
import "golang.org/x/crypto/bcrypt"

// VerifyPassword compares a password with its hash using constant-time comparison
func VerifyPassword(hashedPassword, password string) error {
    // bcrypt.CompareHashAndPassword uses subtle.ConstantTimeCompare internally
    // This prevents timing attacks by taking constant time regardless of where comparison fails
    return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
```

**Understanding subtle.ConstantTimeCompare**:

```go
import "crypto/subtle"

// For custom hash comparisons (if not using bcrypt)
func CompareHashes(hash1, hash2 []byte) bool {
    // subtle.ConstantTimeCompare returns 1 if equal, 0 if not
    // Time taken is function of length, independent of content
    // NOTE: Returns early if lengths differ (acceptable for fixed-length hashes)
    return subtle.ConstantTimeCompare(hash1, hash2) == 1
}
```

**Important Limitations**:
- `subtle.ConstantTimeCompare` leaks length information (returns early if lengths differ)
- This is acceptable for comparing fixed-length hashes (bcrypt hashes are always 60 bytes)
- NEVER use for comparing raw passwords (use bcrypt or similar)

**Best Practices**:
- Always use bcrypt.CompareHashAndPassword for password verification
- Never compare raw passwords directly
- If implementing custom hash comparison, ensure inputs are fixed-length hashes
- Use subtle.ConstantTimeCompare for comparing tokens, HMAC values, etc.

### Preventing Timing Attacks

#### Decision: Use bcrypt for passwords, constant-time comparison for tokens

**Timing Attack Vectors**:

1. **Password Comparison**:
   - MITIGATED: bcrypt handles this automatically
   - Uses constant-time comparison internally
   - Slow hashing algorithm makes timing differences negligible

2. **Token Comparison**:
   - USE: `subtle.ConstantTimeCompare` for comparing token hashes
   - Store SHA-256 hash of tokens in database
   - Compare hashes in constant time

3. **HMAC Verification**:
   - USE: `hmac.Equal` (built-in constant-time comparison)
   - Never use `bytes.Equal` or `==` for HMAC comparison

**Example Token Verification**:

```go
import (
    "crypto/sha256"
    "crypto/subtle"
    "encoding/hex"
)

// StoreRefreshToken stores a hash of the refresh token (not the token itself)
func StoreRefreshToken(userID, token string) error {
    // Hash the token using SHA-256
    hash := sha256.Sum256([]byte(token))
    hashStr := hex.EncodeToString(hash[:])

    // Store hash in database
    return db.SaveRefreshTokenHash(userID, hashStr)
}

// VerifyRefreshToken checks if token hash matches stored hash
func VerifyRefreshToken(userID, token string) (bool, error) {
    // Get stored hash from database
    storedHash, err := db.GetRefreshTokenHash(userID)
    if err != nil {
        return false, err
    }

    // Hash the provided token
    hash := sha256.Sum256([]byte(token))
    hashStr := hex.EncodeToString(hash[:])

    // Compare in constant time
    storedBytes := []byte(storedHash)
    providedBytes := []byte(hashStr)

    return subtle.ConstantTimeCompare(storedBytes, providedBytes) == 1, nil
}
```

**Additional Timing Attack Mitigations**:
- Use bcrypt for all password operations
- Always hash tokens before storing in database
- Use constant-time comparison for all secret comparisons
- Avoid early returns based on secret values
- Log authentication failures at same rate as successes

### JWT Claims to Avoid

#### Decision: Never store sensitive or PII data in JWT claims

**NEVER Store in JWTs**:
1. Passwords or password hashes
2. Credit card information
3. Social Security Numbers (SSN)
4. Driver's license numbers
5. Personal health information (PHI)
6. Full addresses
7. Email addresses (controversial, minimize usage)
8. Phone numbers
9. API keys or secrets
10. Session-specific sensitive state

**Rationale**:

JWTs are signed, not encrypted. Anyone can decode and read the claims. Even signed tokens can be decoded - signing only prevents modification, not reading.

**Safe Claims to Include**:
- User ID (non-sensitive identifier)
- Username (if public)
- Roles (e.g., "user", "admin")
- Permissions (e.g., "read:posts", "write:comments")
- Issuer (iss)
- Audience (aud)
- Expiration (exp)
- Issued at (iat)
- Not before (nbf)
- JWT ID (jti) for revocation tracking

**Example Secure Claims**:

```go
type AccessTokenClaims struct {
    jwt.RegisteredClaims
    UserID      string   `json:"uid"`           // Safe: non-sensitive ID
    Username    string   `json:"username"`      // Safe: public username
    Roles       []string `json:"roles"`         // Safe: authorization info
    Permissions []string `json:"permissions"`   // Safe: authorization info
    // DO NOT ADD: Email, phone, address, SSN, etc.
}

type RefreshTokenClaims struct {
    jwt.RegisteredClaims
    UserID    string `json:"uid"`
    TokenID   string `json:"jti"`  // For revocation tracking
    TokenType string `json:"type"` // Always "refresh"
}
```

**Alternatives for Sensitive Data**:

1. **Server-Side Session Storage**:
   - Store sensitive data in database/cache
   - Reference by user ID from JWT
   - Fetch when needed during request

2. **Encrypted JWTs (JWE)**:
   - Use JSON Web Encryption if sensitive data is required
   - More complex to implement and verify
   - Consider if you really need this (often you don't)

3. **Phantom Token Pattern**:
   - Use opaque token externally
   - Exchange for JWT at API gateway
   - Keep sensitive claims internal

4. **Split Token Pattern**:
   - Signature sent separately from payload
   - More complex to implement
   - Rarely necessary in practice

**Best Practice**:
Keep JWTs minimal with only non-sensitive identity and authorization claims. Store everything else server-side and fetch as needed.

### Additional Security Measures

**1. Always Use HTTPS**:
- REQUIRED in production
- Prevents token theft via man-in-the-middle attacks
- Protects tokens in headers and cookies

**2. Secure Cookie Configuration** (for web applications):
```go
http.SetCookie(w, &http.Cookie{
    Name:     "refresh_token",
    Value:    refreshToken,
    HttpOnly: true,              // Prevents JavaScript access (XSS protection)
    Secure:   true,              // HTTPS only (set in production)
    SameSite: http.SameSiteStrict, // CSRF protection
    Path:     "/auth/refresh",   // Narrow scope
    MaxAge:   int(RefreshTokenExpiry.Seconds()),
})
```

**3. Token Revocation**:
- Maintain revocation list for refresh tokens
- Store token IDs (jti) in database
- Check on each refresh
- Implement "logout all devices" functionality

**4. Rate Limiting**:
- Limit login attempts (e.g., 5 per 15 minutes)
- Limit token refresh attempts
- Prevent brute force attacks

**5. Audit Logging**:
- Log all authentication events
- Track token generation and usage
- Monitor for suspicious patterns

---

## Implementation Checklist for go-platform

### Phase 1: Core JWT Support
- [ ] Implement JWT generation with HS256 and RS256 support
- [ ] Implement JWT validation with all standard claims
- [ ] Create type-safe context key patterns
- [ ] Implement algorithm verification in token parsing
- [ ] Add support for custom claims structures

### Phase 2: Password Hashing
- [ ] Implement bcrypt password hashing with cost factor 12
- [ ] Create password verification using bcrypt
- [ ] Document cost factor tuning recommendations
- [ ] Consider Argon2 as optional alternative

### Phase 3: Middleware
- [ ] Create JWT middleware for Chi router
- [ ] Implement token extraction from Authorization header
- [ ] Implement token extraction from cookies
- [ ] Add error handling with custom error handlers
- [ ] Create role-based access control middleware

### Phase 4: Refresh Tokens
- [ ] Implement refresh token generation
- [ ] Implement refresh token rotation
- [ ] Create refresh token storage interface
- [ ] Add refresh token revocation support
- [ ] Implement "logout all devices" functionality

### Phase 5: Security Hardening
- [ ] Add token length validation
- [ ] Implement rate limiting middleware
- [ ] Add audit logging hooks
- [ ] Create security documentation
- [ ] Add example implementations

### Phase 6: Testing & Documentation
- [ ] Unit tests for all components
- [ ] Integration tests with Chi router
- [ ] Security testing (timing attacks, etc.)
- [ ] Performance benchmarks
- [ ] API documentation
- [ ] Security best practices guide

---

## References

### golang-jwt/jwt Library
- [golang-jwt/jwt/v5 Documentation](https://pkg.go.dev/github.com/golang-jwt/jwt/v5)
- [How to handle JWT in Go - WorkOS](https://workos.com/blog/how-to-handle-jwt-in-go)
- [JWT Tokens in Golang: A Developer's Guide](https://dev.to/kittipat1413/jwt-tokens-in-golang-a-developers-guide-to-secure-apis-46l6)
- [How to Properly Refresh JWTs for Authentication in Golang](https://codevoweb.com/how-to-properly-use-jwt-for-authentication-in-golang/)

### Bcrypt & Password Hashing
- [OWASP Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- [OWASP Top 10:2025 - Cryptographic Failures](https://owasp.org/Top10/2025/A04_2025-Cryptographic_Failures/)
- [Password Hashing Guide 2025: Argon2 vs Bcrypt](https://guptadeepak.com/the-complete-guide-to-password-hashing-argon2-vs-bcrypt-vs-scrypt-vs-pbkdf2-2026/)
- [Hashing in Action: Understanding bcrypt](https://auth0.com/blog/hashing-in-action-understanding-bcrypt/)

### JWT Middleware Patterns
- [go-chi/jwtauth - JWT authentication middleware](https://github.com/go-chi/jwtauth)
- [auth0/go-jwt-middleware](https://github.com/auth0/go-jwt-middleware)
- [Creating a Secure Authentication System with Go, JWT, and Neon](https://neon.com/guides/golang-jwt)

### JWT Security Best Practices
- [JWT Security Best Practices for 2025](https://jwt.app/blog/jwt-best-practices/)
- [JWT Security Best Practices - Curity](https://curity.io/resources/learn/jwt-best-practices/)
- [How to Properly Secure Your JWTs](https://www.softwaresecured.com/post/how-to-properly-secure-your-jwts)
- [Token Best Practices - Auth0](https://auth0.com/docs/secure/tokens/token-best-practices)
- [What Are Refresh Tokens and How to Use Them Securely](https://auth0.com/blog/refresh-tokens-what-are-they-and-when-to-use-them/)

### Timing Attacks & Constant-Time Comparison
- [Avoiding Timing Attacks with Constant-Time Comparisons in Go](https://www.slingacademy.com/article/avoiding-timing-attacks-with-constant-time-comparisons-in-go/)
- [Constant-Time Operations in Go](https://dev.to/rezmoss/constant-time-operations-the-art-of-keeping-secrets-secret-go-crypto-9-26lb)
- [crypto/subtle Package Documentation](https://pkg.go.dev/crypto/subtle)

### JWT Claims Security
- [Why You Should Never Put Sensitive Data in Unencrypted JWTs](https://medium.com/@jezd7588/why-you-should-never-put-sensitive-data-in-unencrypted-jwts-f42aef8073e2)
- [What Are JWT Claims & The Different Types](https://www.descope.com/learn/post/jwt-claims)
- [Advanced JWT Security Best Practices](https://www.aptori.com/blog/jwt-security-best-practices-every-developer-should-know)

---

## Conclusion

This research document provides comprehensive guidance for implementing production-ready JWT authentication in the go-platform library. Key decisions include:

1. **Use golang-jwt/jwt v5** with RS256 for production systems
2. **Bcrypt cost factor 12-13** for password hashing (2025 standard)
3. **Unexported struct context keys** for type-safe value storage
4. **Dual-token pattern** with 15-minute access tokens and 7-day refresh tokens
5. **Never store sensitive data** in JWT claims

All recommendations are based on current (2025) industry best practices, OWASP guidelines, and real-world security considerations. The implementation should prioritize security while maintaining usability and performance.
