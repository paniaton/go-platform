package auth

import "context"

// Claims represents JWT token claims containing user identity and authorization data.
// It includes both standard JWT claims (sub, iat, exp, jti) and custom claims
// (email, roles, permissions) for application-specific use.
type Claims struct {
	// Standard JWT claims (required)

	// Sub is the subject claim - user identifier (UUID or database ID)
	Sub string `json:"sub"`

	// Iat is the issued-at claim - Unix timestamp when token was created
	Iat int64 `json:"iat"`

	// Exp is the expiration claim - Unix timestamp when token becomes invalid
	Exp int64 `json:"exp"`

	// Jti is the JWT ID claim - unique token identifier (prevents replay attacks)
	Jti string `json:"jti"`

	// Custom claims (optional, application-specific)

	// Email is the user's email address
	Email string `json:"email,omitempty"`

	// Roles contains user role names for authorization (e.g., ["admin", "user"])
	Roles []string `json:"roles,omitempty"`

	// Permissions contains fine-grained permission strings (e.g., ["posts:write", "users:read"])
	Permissions []string `json:"permissions,omitempty"`

	// Custom stores additional claims not covered by struct fields
	Custom map[string]interface{} `json:"-"`
}

// contextKey is an unexported type to prevent context key collisions.
// External packages cannot create values of this type, ensuring claims
// can only be set/retrieved via the exported GetClaims function.
type contextKey struct {
	name string
}

// claimsKey is the context key for storing validated JWT claims.
// It uses an unexported type to prevent external packages from setting
// or retrieving claims without using the exported API.
var claimsKey = &contextKey{"claims"}

// GetClaims retrieves validated JWT claims from the request context.
// This function should be called from HTTP handlers on protected routes
// where JWTMiddleware has been applied.

// Returns ErrClaimsNotFound if claims are not present in the context,
// which typically indicates the middleware was not applied to the route.

// Example:

//	func profileHandler(w http.ResponseWriter, r *http.Request) {
//	    claims, err := auth.GetClaims(r.Context())
//	    if err != nil {
//	        http.Error(w, "Unauthorized", http.StatusUnauthorized)
//	        return
//	    }
//	    // Use claims.Sub, claims.Email, claims.Roles
//	}
func GetClaims(ctx context.Context) (*Claims, error) {
	claims, ok := ctx.Value(claimsKey).(*Claims)
	if !ok || claims == nil {
		return nil, ErrClaimsNotFound
	}
	return claims, nil
}

// setClaims stores validated JWT claims in the request context.
// This is an unexported function used internally by JWTMiddleware.
// Applications should not call this function directly.
func setClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}
