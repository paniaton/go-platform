package auth

import (
	"net/http"
	"strings"
)

// JWTMiddleware creates Chi-compatible middleware that validates JWT tokens
// from the Authorization header and stores claims in the request context.
//
// The middleware expects tokens in the format: "Bearer <token>"
//
// On successful validation, claims are added to the request context and can
// be retrieved using GetClaims(r.Context()) in the handler.
//
// On failure, the middleware returns HTTP 401 Unauthorized with a plain text
// error message and does not call the next handler.
//
// Error responses:
//   - Missing Authorization header: "missing authorization token"
//   - Invalid/expired/malformed token: "invalid token signature"
//   - Expired token: "token has expired"
//
// Example:
//
//	app, _ := server.NewApplication()
//	secretKey := []byte(os.Getenv("JWT_SECRET"))
//
//	app.Group("/api", func(r server.Router) {
//	    r.Use(auth.JWTMiddleware(secretKey))
//	    r.Get("/profile", profileHandler)
//	})
func JWTMiddleware(secretKey []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "missing authorization token", http.StatusUnauthorized)
				return
			}

			// Check Bearer scheme
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
				return
			}

			tokenString := parts[1]

			// Validate token
			claims, err := ValidateToken(tokenString, secretKey)
			if err != nil {
				// Return specific error messages
				if err == ErrExpiredToken {
					http.Error(w, "token has expired", http.StatusUnauthorized)
					return
				}
				// For all other errors (malformed, invalid signature, missing claims)
				// return generic "invalid token signature" message
				http.Error(w, "invalid token signature", http.StatusUnauthorized)
				return
			}

			// Store claims in context
			ctx := setClaims(r.Context(), claims)

			// Call next handler with updated context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Middleware to require specific role
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := GetClaims(r.Context())
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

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
