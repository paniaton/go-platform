# Data Model: JWT Authentication & Password Management

**Feature**: 003-jwt-auth | **Date**: 2026-01-04

## Overview

This document defines the data structures for JWT authentication primitives. The auth package maintains a **stateless design** - no token storage or user management. Applications are responsible for persisting user data; this package provides only cryptographic operations and validation logic.

## Core Entities

### 1. Password Hash

**Purpose**: Secure storage representation of user passwords using bcrypt.

**Structure**:
```go
// Not a Go struct - bcrypt produces opaque byte strings
// Format: $2a$[cost]$[22-char salt][31-char hash]
// Example: $2a$12$R9h/cIPz0gi.URNNX3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jWMUW
```

**Fields** (conceptual):
- **Algorithm identifier**: `$2a$` (bcrypt variant)
- **Cost factor**: `12` (number of rounds = 2^12 = 4096 iterations)
- **Salt**: 22-character base64-encoded random salt (128 bits)
- **Hash**: 31-character base64-encoded hash output (184 bits)

**Validation Rules**:
- Total length: ~60 characters
- Format must match bcrypt pattern: `$2[a-z]$\d{2}$[./A-Za-z0-9]{53}$`
- Cost factor must be >= 12 (FR-001)
- Original password limited to 72 bytes due to bcrypt (FR-015)

**State Transitions**: None (immutable after generation)

**Relationships**:
- Stored by application alongside user identifier
- Compared against plaintext password during authentication
- Never transmitted over network or logged

---

### 2. JWT Token

**Purpose**: Signed bearer token containing user claims and metadata for stateless authentication.

**Structure**:
```go
// Not a Go struct - JWT is three base64url-encoded parts separated by dots
// Format: [header].[payload].[signature]
// Example: eyJhbGc...IUzI1NiI.eyJzdWI...joxNjI3.SflKxw...pfKL0
```

**Components**:

#### Header (base64url-decoded):
```json
{
  "alg": "HS256",
  "typ": "JWT"
}
```

#### Payload (base64url-decoded):
```json
{
  "sub": "user-123",                    // Subject: user ID (required, FR-003)
  "email": "user@example.com",          // Custom claim: user email
  "roles": ["admin", "user"],           // Custom claim: user roles (FR-012)
  "iat": 1704326400,                    // Issued at: Unix timestamp (required, FR-003)
  "exp": 1704327300,                    // Expiration: Unix timestamp (required, FR-003)
  "jti": "550e8400-e29b-41d4-a716-446655440000"  // JWT ID: unique identifier (required, FR-003)
}
```

#### Signature (HMAC-SHA256):
```
HMACSHA256(
  base64UrlEncode(header) + "." + base64UrlEncode(payload),
  secret
)
```

**Validation Rules**:
- Must have exactly three parts separated by dots
- Header `alg` must be HS256 (FR-004)
- Required claims: `sub`, `iat`, `exp`, `jti` (FR-003)
- `exp` must be > current time (FR-006)
- `jti` must be unique per token generation (prevents replay attacks)
- Signature must validate against secret key (FR-005)
- Total size should stay <4KB (practical HTTP header limit)

**State Transitions**:
- **Issued** → **Valid** (when `iat` <= now < `exp`)
- **Valid** → **Expired** (when now >= `exp`)
- **Any** → **Invalid** (if signature verification fails)

**Relationships**:
- Generated after successful password validation
- Included in HTTP Authorization header: `Bearer <token>`
- Validated by middleware on protected routes
- Can be refreshed via refresh token mechanism (US4)

---

### 3. Token Claims

**Purpose**: Structured representation of JWT payload for type-safe access in Go code.

**Structure**:
```go
type Claims struct {
    // Standard JWT claims
    Sub string   `json:"sub"`           // User ID (required)
    Iat int64    `json:"iat"`           // Issued at timestamp (required)
    Exp int64    `json:"exp"`           // Expiration timestamp (required)
    Jti string   `json:"jti"`           // JWT ID (required)

    // Custom claims (application-specific)
    Email       string   `json:"email,omitempty"`       // User email
    Roles       []string `json:"roles,omitempty"`       // User roles
    Permissions []string `json:"permissions,omitempty"` // Fine-grained permissions

    // Custom claim storage for flexibility (FR-012)
    Custom map[string]interface{} `json:"-"` // Additional claims not in struct
}
```

**Fields**:
- `Sub` (Subject): User identifier, typically UUID or database ID (required)
- `Iat` (Issued At): Unix timestamp when token was created (required)
- `Exp` (Expiration): Unix timestamp when token becomes invalid (required)
- `Jti` (JWT ID): Unique token identifier, typically UUID v4 (required)
- `Email`: User email address (optional, custom claim)
- `Roles`: User role names for authorization (optional, custom claim)
- `Permissions`: Granular permission strings (optional, custom claim)
- `Custom`: Additional claims not covered by struct fields (optional)

**Validation Rules**:
- `Sub` must be non-empty string
- `Iat` must be <= current Unix timestamp
- `Exp` must be > current Unix timestamp (validated by FR-006)
- `Jti` must be non-empty string, unique per generation
- `Email` must be valid email format if present
- `Roles` and `Permissions` should be non-empty arrays if present
- No sensitive data (passwords, SSNs, credit cards) per security best practices

**State Transitions**: None (immutable after parsing from JWT)

**Relationships**:
- Embedded in JWT token as payload
- Extracted by middleware and stored in request context (FR-008)
- Retrieved by handlers via `GetClaims(ctx)` function
- Used for authorization decisions by application

---

### 4. Refresh Token

**Purpose**: Long-lived token used to obtain new access tokens without re-authentication.

**Structure**:
```go
// Refresh tokens are also JWTs but with minimal claims and longer expiration
// Format: Same as JWT Token (header.payload.signature)
```

**Payload** (base64url-decoded):
```json
{
  "sub": "user-123",                    // Subject: user ID (required)
  "type": "refresh",                    // Token type discriminator
  "iat": 1704326400,                    // Issued at (required)
  "exp": 1704931200,                    // Expiration: 7 days default (FR-010)
  "jti": "660e8400-e29b-41d4-a716-446655440001"  // JWT ID (required)
}
```

**Validation Rules**:
- Must have `type: "refresh"` claim to distinguish from access tokens
- Longer expiration than access tokens (default 7 days vs 15 minutes)
- Required claims: `sub`, `iat`, `exp`, `jti`
- Should NOT contain sensitive user data (email, roles) - minimal claims only
- Signature validation required (same as access tokens)

**State Transitions**:
- **Issued** → **Valid** (when `iat` <= now < `exp`)
- **Valid** → **Consumed** (when used to generate new access token - application responsibility to track if needed)
- **Valid** → **Expired** (when now >= `exp`)
- **Any** → **Invalid** (if signature verification fails)

**Relationships**:
- Issued alongside access token during initial authentication
- Submitted to refresh endpoint to obtain new access token
- Application decides whether to track "consumed" state (token revocation)
- Not stored by auth package (stateless design, FR-016)

---

## Context Key Pattern

**Purpose**: Type-safe storage of validated claims in request context.

**Structure**:
```go
// Unexported type prevents external packages from creating conflicting keys
type contextKey struct {
    name string
}

// Package-level variable for claims context key
var claimsKey = &contextKey{"claims"}
```

**Usage Pattern**:
```go
// Middleware stores claims
ctx := context.WithValue(r.Context(), claimsKey, claims)

// Handler retrieves claims via exported getter
claims, err := auth.GetClaims(ctx)
```

**Validation Rules**:
- Context key MUST be unexported (lowercase) struct type
- Getter function MUST be exported (uppercase)
- Getter MUST return error if claims not found in context
- Claims MUST be validated before storing in context

**Relationships**:
- Set by JWT validation middleware (FR-008)
- Retrieved by application handlers
- Scoped to single HTTP request (context lifecycle)

---

## Error Types

**Purpose**: Structured error responses for authentication failures.

**Structure**:
```go
type AuthError struct {
    Code    string  // Machine-readable error code
    Message string  // Human-readable message (returned to client)
    Cause   error   // Underlying error (logged, not returned)
}
```

**Error Codes**:
- `missing_token`: No Authorization header present
- `invalid_token`: Malformed token or signature validation failed
- `expired_token`: Token exp claim < current time
- `invalid_password`: Password hash comparison failed
- `weak_password`: Password doesn't meet strength requirements (FR-002)
- `password_too_long`: Password exceeds 72 bytes (FR-015)

**HTTP Mapping** (FR-009):
- All auth errors → HTTP 401 Unauthorized
- Error message in plain text response body
- `Code` used for logging/metrics, not returned to client

**Relationships**:
- Returned by all auth package functions
- Logged by middleware with context (correlation ID, user agent)
- Converted to HTTP response by middleware

---

## Configuration Structures

**Purpose**: Configurable parameters for auth operations.

**Structure**:
```go
type Config struct {
    // JWT configuration
    SecretKey          []byte        // HMAC secret for signing (required)
    AccessTokenTTL     time.Duration // Access token expiration (default: 15min, FR-010)
    RefreshTokenTTL    time.Duration // Refresh token expiration (default: 7days, FR-010)

    // Password configuration
    BcryptCost         int           // Bcrypt cost factor (default: 12, FR-001)

    // Validation configuration
    AllowedIssuers     []string      // Optional: validate iss claim
    RequireAudience    bool          // Optional: enforce aud claim validation
    ClockSkewTolerance time.Duration // Optional: tolerance for time sync issues (default: 1min)
}
```

**Validation Rules**:
- `SecretKey` must be >= 32 bytes (256 bits for HS256)
- `AccessTokenTTL` must be > 0 (typically 5-60 minutes)
- `RefreshTokenTTL` must be > AccessTokenTTL (typically days/weeks)
- `BcryptCost` must be >= 12 (FR-001)
- `ClockSkewTolerance` should be small (0-5 minutes) to prevent abuse

**Defaults**:
```go
var DefaultConfig = Config{
    AccessTokenTTL:     15 * time.Minute,
    RefreshTokenTTL:    7 * 24 * time.Hour,
    BcryptCost:         12,
    ClockSkewTolerance: 1 * time.Minute,
}
```

---

## Data Flow Examples

### Authentication Flow (US1 + US2)
```
1. User provides password (plaintext)
2. Application retrieves stored password hash from database
3. auth.ValidatePassword(plaintext, hash) → bool
4. If valid, auth.GenerateToken(claims, config) → JWT string
5. JWT returned to client in response
```

### Protected Route Access (US3)
```
1. Client sends request with Authorization: Bearer <token>
2. Middleware extracts token from header
3. auth.ValidateToken(token, secretKey) → Claims or error
4. If valid, claims stored in context via contextKey
5. Handler retrieves claims via auth.GetClaims(ctx)
6. Handler uses claims for authorization decisions
```

### Token Refresh (US4)
```
1. Client sends refresh token to refresh endpoint
2. auth.ValidateToken(refreshToken, secretKey) → Claims or error
3. Verify token type == "refresh"
4. Generate new access token: auth.GenerateToken(claims, config)
5. Optionally generate new refresh token (token rotation)
6. Return new tokens to client
```

---

## Security Considerations

### What NOT to Store in JWTs
- Passwords (hashed or plaintext)
- Social Security Numbers, credit cards, PII
- API keys, secrets, credentials
- Large binary data (file contents, images)
- Frequently changing data (defeats JWT caching benefits)

### What IS Safe to Store
- User ID (UUID, database ID)
- Username (non-sensitive identifier)
- User roles (e.g., "admin", "user", "moderator")
- Permissions (e.g., "posts:write", "users:read")
- Email address (if not considered PII in your jurisdiction)
- Tenant/organization ID (for multi-tenant systems)

### Size Constraints
- Target: <1KB per JWT (fits comfortably in HTTP headers)
- Maximum: 4KB (practical HTTP header limit)
- Minimize custom claims to reduce token size
- Avoid deeply nested JSON in custom claims

---

## Testing Data

### Test Secrets (Never use in production)
```go
const TestSecretKey = "test-secret-key-min-32-bytes-long-for-hs256-algorithm"
const TestPassword = "TestP@ssw0rd123"
const TestPasswordHash = "$2a$12$R9h/cIPz0gi.URNNX3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jWMUW"
```

### Test Claims
```go
var TestClaims = Claims{
    Sub:   "test-user-123",
    Email: "test@example.com",
    Roles: []string{"user", "tester"},
    Iat:   time.Now().Unix(),
    Exp:   time.Now().Add(15 * time.Minute).Unix(),
    Jti:   "test-jti-" + uuid.New().String(),
}
```

---

## Appendix: JWT Standard Claims Reference

| Claim | Name | Type | Required | Description |
|-------|------|------|----------|-------------|
| `sub` | Subject | string | ✅ Yes | User identifier (e.g., UUID, user ID) |
| `iss` | Issuer | string | Optional | Token issuer (e.g., "auth.example.com") |
| `aud` | Audience | string/array | Optional | Intended recipients (e.g., ["api.example.com"]) |
| `exp` | Expiration | int64 | ✅ Yes | Unix timestamp when token expires |
| `nbf` | Not Before | int64 | Optional | Unix timestamp before which token is invalid |
| `iat` | Issued At | int64 | ✅ Yes | Unix timestamp when token was created |
| `jti` | JWT ID | string | ✅ Yes | Unique token identifier (UUID recommended) |

**Source**: RFC 7519 - JSON Web Token (JWT)
