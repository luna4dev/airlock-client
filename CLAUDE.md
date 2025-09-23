# Airlock Client Package

## Overview
Shared client module for airlock authentication service that provides middleware to parse JWT tokens and provide authorization for browser clients.

## Current Status
- ✅ **IMPLEMENTED** - Full JWT authentication middleware for Go services
- ✅ **IMPLEMENTED** - Support for both standard HTTP and Gin framework
- ✅ **IMPLEMENTED** - JWT token validation with signature verification
- ✅ **IMPLEMENTED** - Context integration for user data access
- ✅ **IMPLEMENTED** - Utility functions for extracting user information

## Architecture

### Core Components
- **`auth/types.go`** - JWT claims structure (`AirlockJWTClaimsV1`)
- **`auth/validator.go`** - Token validation and header parsing logic
- **`alchttp/`** - Standard HTTP middleware implementation
- **`alcgin/`** - Gin framework middleware implementation
- **`examples/`** - Working example servers for both frameworks

### JWT Token Structure
The package expects JWT tokens with the following structure:
```go
type AirlockJWTClaimsV1 struct {
    UserID string `json:"user_id"`
    jwt.RegisteredClaims
}
```

### Middleware Features
- **Token Extraction** - Parses `Authorization: Bearer <token>` headers
- **Signature Validation** - Verifies HMAC-SHA256 signed tokens
- **Claims Validation** - Checks issuer, expiration, and custom claims
- **Context Integration** - Injects user data into request/Gin context
- **Error Handling** - Returns appropriate HTTP 401 responses

## Usage Examples

### Standard HTTP Server
```go
import "github.com/luna4dev/airlock-client/alchttp"

// Apply middleware to protected routes
mux.Handle("/protected", alchttp.NewAuthMiddleware(protectedHandler))

// Extract user from context in handlers
user, exists := alchttp.GetUserFromContext(r.Context())
userID, err := alchttp.RequireUserIDFromContext(r.Context())
```

### Gin Framework
```go
import "github.com/luna4dev/airlock-client/alcgin"

// Apply middleware to route groups
protected := r.Group("/")
protected.Use(alcgin.NewAuthMiddleware())

// Extract user from Gin context
user, exists := alcgin.GetUserFromContext(c)
userID, err := alcgin.RequireUserIDFromContext(c)
```

## Required Environment Variables
- `JWT_SECRET` - Secret key for JWT token signing/validation (required)
- `JWT_ISSUER` - Expected issuer name for token validation (required)

## Development Commands
- `go mod tidy` - Install dependencies
- `go test ./...` - Run tests
- `go build ./...` - Build package
- `go run examples/gin_server.go` - Run Gin example server
- `go run examples/http_server.go` - Run HTTP example server