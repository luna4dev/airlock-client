# Airlock Client Package

## Overview
Shared client module for airlock authentication service that provides middleware to parse JWT tokens and provide authorization for browser clients.

## Current Status
- Airlock server issues JWT tokens 
- Browser clients use JWT tokens to call services
- No permissions system currently - just basic token validation
- JWT tokens have 30-day expiration, HS256 signing, UserID in custom claims

## JWT Token Structure
```go
func GenerateBearerToken(userID string) (string, error) {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "default-secret-change-in-production"
    }

    claims := JWTClaims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    "airlock",
            Subject:   userID,
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)), // 30 days
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}
```

## Action Items

1. **Set up Go dependencies** - Add JWT library and HTTP middleware dependencies
2. **Define JWT structure** - Create the JWTClaims struct matching token generation
3. **Implement token parsing middleware** - Extract and validate JWT from Authorization header
4. **Create validation logic** - Verify token signature, expiration, and issuer
5. **Add context integration** - Store user info in request context for downstream handlers
6. **Create utility functions** - Helper functions to extract user data from context

## Package Features
- Middleware function for HTTP handlers (Gin, Echo, standard net/http)
- Token validation with configurable JWT secret
- User context extraction utilities
- Error handling for invalid/expired tokens

## Required Environment Variables
- `JWT_SECRET` - Secret key for JWT token signing/validation (required)
- `JWT_ISSUER` - Expected issuer name for token validation (required)

## Commands
- `go mod tidy` - Install dependencies
- `go test ./...` - Run tests
- `go build ./...` - Build package