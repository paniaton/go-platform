 Package auth provides JWT-based authentication and password management primitives
 for Go applications. It offers secure password hashing with bcrypt, JWT token
 generation and validation, and Chi middleware for protecting HTTP routes.

 This is a library package that provides authentication building blocks. Applications
 are responsible for user storage, registration workflows, and session management.

## Password Management

 The package provides bcrypt-based password hashing with a cost factor of 12:

``` go
    hash, err := auth.HashPassword("SecureP@ssw0rd123")
    if err != nil {
        // Handle error
    }
    // Store hash in database

    // During login:
    err = auth.ValidatePassword(userInput, storedHash)
    if err != nil {
        // Invalid password
    }
```

 Password strength validation is also available:

``` go
    err := auth.ValidatePasswordStrength(password)
    if err != nil {
        // Password doesn't meet requirements
    }
```

## JWT Token Generation

 Generate signed JWT tokens with user claims:

``` go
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

## JWT Validation Middleware

 Protect Chi routes with automatic JWT validation:

``` go
    app, _ := server.NewApplication()
    secretKey := []byte(os.Getenv("JWT_SECRET"))

    // Protected routes
    app.Group("/api", func(r server.Router) {
        r.Use(auth.JWTMiddleware(secretKey))
        r.Get("/profile", profileHandler)
    })

    func profileHandler(w http.ResponseWriter, r *http.Request) {
        claims, _ := auth.GetClaims(r.Context())
        // Use claims.Sub, claims.Email, claims.Roles
    }
```

## Token Refresh

 Generate and use refresh tokens for extended sessions:

``` go
    // During login
    accessToken, _ := auth.GenerateToken(claims, secretKey)
    refreshToken, _ := auth.GenerateRefreshToken(userID, secretKey)

    // At refresh endpoint
    claims, err := auth.ValidateToken(refreshToken, secretKey)
    if err != nil {
        // Invalid or expired refresh token
    }
    newAccessToken, _ := auth.GenerateToken(newClaims, secretKey)
```

## Security Considerations

- Secret keys must be >= 32 bytes (256 bits)
- Store secret keys securely (environment variables, secrets manager)
- Always use HTTPS in production (tokens sent in Authorization header)
- Password hashing is slow by design (bcrypt cost factor 12)
- Token validation uses constant-time comparison to prevent timing attacks
- This package does NOT implement token revocation (stateless design)

 For complete documentation and examples, see:
- specs/003-jwt-auth/quickstart.md
- specs/003-jwt-auth/contracts/public-api.md
package auth
