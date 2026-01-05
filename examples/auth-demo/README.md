# Authentication Demo

Complete authentication example using the auth package.

## Features

- User registration with password validation
- Login with JWT token generation
- Token refresh mechanism
- Protected routes with middleware
- Role-based authorization (admin routes)
- In-memory user storage (for demo purposes)

## Running the Demo

```bash
cd examples/auth-demo
go run main.go
```

Server starts on `http://localhost:8080`

## Testing the API

### 1. Register a User

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"SecureP@ss123"}'
```

### 2. Login

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"SecureP@ss123"}'
```

Response:
```json
{
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "token_type": "Bearer",
  "expires_in": "900"
}
```

### 3. Access Protected Route

```bash
TOKEN="<your-access-token>"

curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer $TOKEN"
```

### 4. Refresh Token

```bash
REFRESH_TOKEN="<your-refresh-token>"

curl -X POST http://localhost:8080/refresh \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}"
```

### 5. Access Admin Route (requires admin role)

```bash
curl http://localhost:8080/admin/users \
  -H "Authorization: Bearer $TOKEN"
```

Note: Default users have "user" role. Manually modify code to create admin users for testing.

## Complete Flow Example

```bash
# 1. Register
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"MyP@ssw0rd123"}'

# 2. Login and capture tokens
RESPONSE=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"MyP@ssw0rd123"}')

ACCESS_TOKEN=$(echo $RESPONSE | jq -r '.access_token')
REFRESH_TOKEN=$(echo $RESPONSE | jq -r '.refresh_token')

# 3. Access protected route
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer $ACCESS_TOKEN"

# 4. Refresh access token
NEW_RESPONSE=$(curl -s -X POST http://localhost:8080/refresh \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}")

NEW_ACCESS_TOKEN=$(echo $NEW_RESPONSE | jq -r '.access_token')
```

## Code Structure

- **Registration**: Password strength validation, bcrypt hashing
- **Login**: Password verification, dual token generation (access + refresh)
- **Refresh**: Refresh token validation, new access token generation
- **Protected Routes**: JWT middleware automatically validates tokens
- **Role-Based Auth**: Custom middleware checks user roles

## Security Notes

⚠️ This is a **demo application**:

- Uses in-memory storage (data lost on restart)
- Default secret key (change for production: `export JWT_SECRET="your-secret"`)
- No rate limiting
- No token revocation/blacklisting
- No password reset functionality

For production use:
- Implement persistent storage (database)
- Use secure secret management
- Add rate limiting
- Implement proper session management
- Add comprehensive logging and monitoring

## Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | /register | Public | Register new user |
| POST | /login | Public | Login and get tokens |
| POST | /refresh | Public | Refresh access token |
| GET | /api/profile | Protected | Get user profile |
| GET | /admin/users | Admin | List all users |

## Environment Variables

- `JWT_SECRET`: Secret key for JWT signing (default: demo key)

## Dependencies

- `github.com/yourorg/go-platform/pkg/auth` - Authentication package
- `github.com/yourorg/go-platform/pkg/server` - Chi application builder
- `github.com/google/uuid` - UUID generation
