package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yourorg/go-platform/pkg/auth"
	"github.com/yourorg/go-platform/pkg/server"
)

// In-memory user storage for demonstration
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Roles        []string
}

var (
	users      = make(map[string]*User) // email -> user
	usersMutex sync.RWMutex
	secretKey  = []byte(getEnvOrDefault("JWT_SECRET", "demo-secret-key-min-32-bytes-for-hs256-algorithm"))
)

func main() {
	app, err := server.NewApplication(server.WithPort(":8080"))
	if err != nil {
		log.Fatal(err)
	}

	// Public routes

	app.Post("/register", registerHandler)
	app.Post("/login", loginHandler)
	app.Post("/refresh", refreshHandler)

	// Protected routes
	app.Group("/api", func(r server.Router) {
		r.Use(auth.JWTMiddleware(secretKey))
		r.Get("/profile", profileHandler)
	})

	// Admin routes
	app.Group("/admin", func(r server.Router) {
		r.Use(auth.JWTMiddleware(secretKey))
		r.Use(auth.RequireRole("admin"))
		r.Get("/users", listUsersHandler)
	})

	log.Println("Auth demo server starting on :8080")
	log.Println("Try: curl -X POST http://localhost:8080/register -d '{\"email\":\"user@example.com\",\"password\":\"SecureP@ss123\"}'")

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate password strength
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Check if user exists
	usersMutex.RLock()
	_, exists := users[req.Email]
	usersMutex.RUnlock()

	if exists {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}

	// Hash password
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Create user
	user := &User{
		ID:           uuid.New().String(),
		Email:        req.Email,
		PasswordHash: hash,
		Roles:        []string{"user"},
	}

	usersMutex.Lock()
	users[req.Email] = user
	usersMutex.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User registered successfully",
		"user_id": user.ID,
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Get user
	usersMutex.RLock()
	user, exists := users[req.Email]
	usersMutex.RUnlock()

	if !exists {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Validate password
	if err := auth.ValidatePassword(req.Password, user.PasswordHash); err != nil {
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

	accessToken, err := auth.GenerateToken(claims, secretKey)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := auth.GenerateRefreshToken(user.ID, secretKey)
	if err != nil {
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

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

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate refresh token
	claims, err := auth.ValidateToken(req.RefreshToken, secretKey)
	if err != nil {
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	// Get user to ensure they still exist
	usersMutex.RLock()
	var user *User
	for _, u := range users {
		if u.ID == claims.Sub {
			user = u
			break
		}
	}
	usersMutex.RUnlock()

	if user == nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	// Generate new access token
	newClaims := &auth.Claims{
		Sub:   user.ID,
		Email: user.Email,
		Roles: user.Roles,
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(15 * time.Minute).Unix(),
		Jti:   uuid.New().String(),
	}

	newToken, err := auth.GenerateToken(newClaims, secretKey)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"access_token": newToken,
		"token_type":   "Bearer",
		"expires_in":   "900",
	})
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.GetClaims(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id": claims.Sub,
		"email":   claims.Email,
		"roles":   claims.Roles,
	})
}

func listUsersHandler(w http.ResponseWriter, r *http.Request) {
	usersMutex.RLock()
	defer usersMutex.RUnlock()

	userList := make([]map[string]interface{}, 0, len(users))
	for _, user := range users {
		userList = append(userList, map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"roles": user.Roles,
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"users": userList,
		"count": len(userList),
	})
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
