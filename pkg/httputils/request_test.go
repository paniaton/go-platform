package httputils

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

// T070: Request builder tests
func TestNewRequest_GET(t *testing.T) {
	req, err := NewRequest("GET", "https://api.example.com/users", nil)

	assert.NoError(t, err)
	assert.NotNil(t, req)
	assert.Equal(t, "GET", req.Method)
	assert.Equal(t, "https://api.example.com/users", req.URL.String())
}

func TestNewRequest_POST_JSON(t *testing.T) {
	payload := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	req, err := NewJSONRequest("POST", "https://api.example.com/users", payload)

	assert.NoError(t, err)
	assert.NotNil(t, req)
	assert.Equal(t, "POST", req.Method)
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))

	// Verify body
	body, _ := io.ReadAll(req.Body)
	var decoded map[string]interface{}
	json.Unmarshal(body, &decoded)
	assert.Equal(t, "John Doe", decoded["name"])
	assert.Equal(t, "john@example.com", decoded["email"])
}

func TestNewRequest_WithHeaders(t *testing.T) {
	req, _ := NewRequest("GET", "https://api.example.com/users", nil)

	req = WithHeader(req, "Authorization", "Bearer token123")
	req = WithHeader(req, "X-Request-ID", "req-456")

	assert.Equal(t, "Bearer token123", req.Header.Get("Authorization"))
	assert.Equal(t, "req-456", req.Header.Get("X-Request-ID"))
}

func TestNewRequest_WithQueryParams(t *testing.T) {
	req, _ := NewRequest("GET", "https://api.example.com/users", nil)

	req = WithQuery(req, "page", "1")
	req = WithQuery(req, "limit", "10")
	req = WithQuery(req, "sort", "name")

	// Check that all parameters are present (order not guaranteed)
	query := req.URL.Query()
	assert.Equal(t, "1", query.Get("page"))
	assert.Equal(t, "10", query.Get("limit"))
	assert.Equal(t, "name", query.Get("sort"))
}

func TestNewRequest_WithBearerToken(t *testing.T) {
	req, _ := NewRequest("GET", "https://api.example.com/users", nil)
	req = WithBearerToken(req, "my-secret-token")

	assert.Equal(t, "Bearer my-secret-token", req.Header.Get("Authorization"))
}

func TestNewRequest_WithBasicAuth(t *testing.T) {
	req, _ := NewRequest("GET", "https://api.example.com/users", nil)
	req = WithBasicAuth(req, "username", "password")

	username, password, ok := req.BasicAuth()
	assert.True(t, ok)
	assert.Equal(t, "username", username)
	assert.Equal(t, "password", password)
}
