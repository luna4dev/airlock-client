# Airlock Client

Shared Go client library for airlock authentication service that provides middleware to parse JWT tokens and provide authorization for Luna4 services.

## Features

- 🔐 JWT token validation with signature, expiration, and issuer verification
- 🌐 Support for standard `net/http` and Gin frameworks
- 📦 Context integration to pass user data to handlers
- 🛠️ Utility functions for easy user data extraction
- ⚡ Stateless design for high performance

## Installation

```bash
go get github.com/luna4dev/airlock-client
```

## Quick Start

### Environment Variables

Set these required environment variables:

```bash
export JWT_SECRET="your-secret-key"
export JWT_ISSUER="your-jwt-issuer" 
```

### Standard HTTP Server

```go
package main

import (
    "net/http"
    "github.com/luna4dev/airlock-client/middleware"
)

func main() {
    mux := http.NewServeMux()
    
    // Protected endpoint
    protectedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract user ID from context
        userID, err := middleware.RequireUserID(r.Context())
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        
        w.Write([]byte("Hello user: " + userID))
    })
    
    // Apply auth middleware
    mux.Handle("/protected", middleware.AuthMiddleware(protectedHandler))
    
    http.ListenAndServe(":8080", mux)
}
```

### Gin Server

```go
package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/luna4dev/airlock-client/middleware"
)

func main() {
    r := gin.Default()
    
    // Apply middleware to protected routes
    protected := r.Group("/")
    protected.Use(middleware.GinAuthMiddleware())
    {
        protected.GET("/protected", func(c *gin.Context) {
            // Extract user ID from Gin context
            userID, err := middleware.RequireUserIDFromGin(c)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
                return
            }
            
            c.JSON(http.StatusOK, gin.H{"message": "Hello user: " + userID})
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

### Standard HTTP Middleware

```go
// Apply to handlers
middleware.AuthMiddleware(handler)

// Extract user data
user, exists := middleware.GetUserFromContext(ctx)
userID, exists := middleware.GetUserID(ctx)
user, err := middleware.RequireUser(ctx)
userID, err := middleware.RequireUserID(ctx)
```

### Gin Middleware

```go
// Apply to routes
r.Use(middleware.GinAuthMiddleware())

// Extract user data
user, exists := middleware.GetUserFromGinContext(c)
userID, exists := middleware.GetUserIDFromGin(c)
user, err := middleware.RequireUserFromGin(c)
userID, err := middleware.RequireUserIDFromGin(c)
```

### Token Validation

```go
import "github.com/luna4dev/airlock-client/auth"

// Validate a token string
claims, err := auth.ValidateToken(tokenString)

// Extract token from Authorization header
token, err := auth.ExtractTokenFromHeader("Bearer eyJhbGci...")
```

## Usage Examples

### Running Example Servers

```bash
# Standard HTTP server
cd examples && go run http_server.go

# Gin server  
cd examples && go run gin_server.go
```

## Error Handling

The middleware handles these scenarios:

- ❌ Missing `Authorization` header → 401 Unauthorized
- ❌ Invalid token format → 401 Unauthorized  
- ❌ Expired token → 401 Unauthorized
- ❌ Wrong issuer → 401 Unauthorized
- ❌ Invalid signature → 401 Unauthorized
- ❌ Missing environment variables → 500 Internal Server Error

## JWT Token Requirements

Your JWT tokens must include:

```json
{
  "user_id": "string",
  "iss": "issue", // Must match JWT_ISSUER env var
  "sub": "string", 
  "exp": 1234567890,
  "iat": 1234567890
}
```

## Development

### Commands

```bash
go mod tidy          # Install dependencies
go test ./...        # Run tests
go build ./...       # Build package
```
