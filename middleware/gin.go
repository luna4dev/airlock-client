package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luna4dev/airlock-client/auth"
)

const (
	GinUserKey = "user"
)

// GinAuthMiddleware returns a Gin middleware that validates JWT tokens
func GinAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		tokenString, err := auth.ExtractTokenFromHeader(authHeader)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Validate token
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Add user info to Gin context
		c.Set(GinUserKey, claims)
		c.Next()
	}
}

// GetUserFromGinContext extracts user claims from Gin context
func GetUserFromGinContext(c *gin.Context) (*auth.AirlockJWTClaimsV1, bool) {
	value, exists := c.Get(GinUserKey)
	if !exists {
		return nil, false
	}

	claims, ok := value.(*auth.AirlockJWTClaimsV1)
	return claims, ok
}

// GetUserIDFromGin extracts just the user ID from Gin context
func GetUserIDFromGin(c *gin.Context) (string, bool) {
	claims, ok := GetUserFromGinContext(c)
	if !ok || claims == nil {
		return "", false
	}
	return claims.Subject, true
}

// RequireUserIDFromGin extracts user ID from Gin context, returning error if not found
func RequireUserIDFromGin(c *gin.Context) (string, error) {
	userID, exists := GetUserIDFromGin(c)
	if !exists {
		return "", errors.New("user not found in context")
	}
	return userID, nil
}

// RequireUserFromGin extracts user claims from Gin context, returning error if not found
func RequireUserFromGin(c *gin.Context) (*auth.AirlockJWTClaimsV1, error) {
	user, exists := GetUserFromGinContext(c)
	if !exists {
		return nil, errors.New("user not found in context")
	}
	return user, nil
}
