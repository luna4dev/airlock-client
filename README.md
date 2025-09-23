# Airlock Client

Go middleware library for JWT authentication that provides seamless integration with HTTP and Gin web frameworks.

## Features

- 🔐 **JWT Token Validation** - Signature, expiration, and issuer verification
- 🌐 **Multi-Framework Support** - Standard `net/http` and Gin frameworks
- 📦 **Context Integration** - Automatic user data injection into request context
- 🛠️ **Utility Functions** - Easy user data extraction helpers
- ⚡ **High Performance** - Stateless design with minimal overhead
- 🔒 **Security First** - Comprehensive error handling and validation

## Installation

```bash
go get github.com/luna4dev/airlock-client
```

## Quick Start

### Environment Setup

Set these required environment variables:

```bash
export JWT_SECRET="your-secret-key"
export JWT_ISSUER="your-jwt-issuer"
```

### Standard HTTP Server

```go
package main

import (
    "encoding/json"
    "net/http"
    "github.com/luna4dev/airlock-client/alchttp"
)

func main() {
    mux := http.NewServeMux()

    // Protected endpoint
    protectedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract user from context
        user, exists := alchttp.GetUserFromContext(r.Context())
        if !exists {
            http.Error(w, "User not found", http.StatusInternalServerError)
            return
        }

        response := map[string]string{
            "message": "Hello " + user.UserID,
            "issuer":  user.Issuer,
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
    })

    // Apply auth middleware
    mux.Handle("/protected", alchttp.NewAuthMiddleware(protectedHandler))

    // Public endpoint
    mux.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Public endpoint - no auth required"))
    })

    http.ListenAndServe(":8080", mux)
}
```

### Gin Framework

```go
package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/luna4dev/airlock-client/alcgin"
)

func main() {
    r := gin.Default()

    // Public routes
    r.GET("/public", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "Public endpoint"})
    })

    // Protected routes with middleware
    protected := r.Group("/")
    protected.Use(alcgin.NewAuthMiddleware())
    {
        protected.GET("/protected", func(c *gin.Context) {
            // Extract user from Gin context
            user, exists := alcgin.GetUserFromContext(c)
            if !exists {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
                return
            }

            c.JSON(http.StatusOK, gin.H{
                "message": "Hello " + user.UserID,
                "issuer":  user.Issuer,
            })
        })

        protected.GET("/profile", func(c *gin.Context) {
            userID, err := alcgin.RequireUserIDFromContext(c)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
                return
            }

            c.JSON(http.StatusOK, gin.H{"user_id": userID})
        })
    }

    r.Run(":8080")
}
```

## API Reference

### JWT Claims Structure

```go
type AirlockJWTClaimsV1 struct {
    UserID string `json:"user_id"`
    jwt.RegisteredClaims
}
```

### Standard HTTP Package (`alchttp`)

**Middleware:**
```go
// Apply to individual handlers
mux.Handle("/protected", alchttp.NewAuthMiddleware(handler))
```

**Context Utilities:**
```go
// Extract user claims (returns nil if not found)
user, exists := alchttp.GetUserFromContext(ctx)

// Extract just the user ID
userID, exists := alchttp.GetUserIDFromContext(ctx)

// Require user claims (returns error if not found)
user, err := alchttp.RequireUserFromContext(ctx)

// Require user ID (returns error if not found)
userID, err := alchttp.RequireUserIDFromContext(ctx)
```

### Gin Package (`alcgin`)

**Middleware:**
```go
// Apply to route groups
protected := r.Group("/")
protected.Use(alcgin.NewAuthMiddleware())

// Or apply to individual routes
r.GET("/protected", alcgin.NewAuthMiddleware(), handler)
```

**Context Utilities:**
```go
// Extract user claims (returns nil if not found)
user, exists := alcgin.GetUserFromContext(c)

// Extract just the user ID
userID, exists := alcgin.GetUserIDFromContext(c)

// Require user claims (returns error if not found)
user, err := alcgin.RequireUserFromContext(c)

// Require user ID (returns error if not found)
userID, err := alcgin.RequireUserIDFromContext(c)
```

### Token Validation (`auth`)

```go
import "github.com/luna4dev/airlock-client/auth"

// Validate a token string directly
claims, err := auth.ValidateToken(tokenString)

// Extract token from Authorization header
token, err := auth.ExtractTokenFromHeader("Bearer eyJhbGci...")
```

## Testing with cURL

```bash
# Test public endpoint
curl http://localhost:8080/public

# Test protected endpoint (will return 401)
curl http://localhost:8080/protected

# Test with valid JWT token
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" http://localhost:8080/protected
```

## Error Handling

The middleware automatically handles common authentication scenarios:

| Scenario | HTTP Status | Response |
|----------|-------------|----------|
| Missing Authorization header | 401 Unauthorized | `missing authorization token` |
| Invalid token format | 401 Unauthorized | `invalid token format` |
| Expired token | 401 Unauthorized | `token validation failed` |
| Wrong issuer | 401 Unauthorized | `token validation failed: invalid issuer` |
| Invalid signature | 401 Unauthorized | `token validation failed` |
| Missing JWT_SECRET | 500 Internal Server Error | `JWT_SECRET environment variable not set` |
| Missing JWT_ISSUER | 500 Internal Server Error | `JWT_ISSUER environment variable not set` |

## JWT Token Requirements

Your JWT tokens must be signed with HMAC-SHA256 and include these claims:

```json
{
  "user_id": "string",          // Custom claim for user identification
  "iss": "your-issuer",         // Must match JWT_ISSUER env var
  "sub": "subject-string",      // Standard subject claim
  "exp": 1234567890,            // Expiration timestamp
  "iat": 1234567890             // Issued at timestamp
}
```

## Examples

Run the included example servers:

```bash
# Standard HTTP server example
go run examples/http_server.go

# Gin framework example
go run examples/gin_server.go
```

Both examples will start a server on `:8080` with `/public` and `/protected` endpoints.

## Development

### Build and Test

```bash
# Install dependencies
go mod tidy

# Run tests
go test ./...

# Build all packages
go build ./...

# Run examples
go run examples/gin_server.go
go run examples/http_server.go
```

### Project Structure

```
airlock-client/
├── auth/                    # Core JWT validation logic
│   ├── types.go            # JWT claims structures
│   └── validator.go        # Token validation functions
├── alchttp/                # Standard HTTP middleware
│   └── airlock_client_http.go
├── alcgin/                 # Gin framework middleware
│   └── airlock_client_gin.go
└── examples/               # Example implementations
    ├── http_server.go      # Standard HTTP example
    └── gin_server.go       # Gin framework example
```

## License

This project is part of the Luna4 ecosystem.