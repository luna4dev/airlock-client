package alcgin

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luna4dev/airlock-client/auth"
)

const (
	GinUserKey = "user"
)

// NewAuthMiddleware returns a Gin middleware that validates JWT tokens
func NewAuthMiddleware() gin.HandlerFunc {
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
func GetUserFromContext(c *gin.Context) (*auth.AirlockJWTClaimsV1, bool) {
	value, exists := c.Get(GinUserKey)
	if !exists {
		return nil, false
	}

	claims, ok := value.(*auth.AirlockJWTClaimsV1)
	return claims, ok
}

// GetUserIDFromGin extracts just the user ID from Gin context
func GetUserIDFromContext(c *gin.Context) (string, bool) {
	claims, ok := GetUserFromContext(c)
	if !ok || claims == nil {
		return "", false
	}
	return claims.Subject, true
}

// RequireUserIDFromGin extracts user ID from Gin context, returning error if not found
func RequireUserIDFromContext(c *gin.Context) (string, error) {
	userID, exists := GetUserIDFromContext(c)
	if !exists {
		return "", errors.New("user not found in context")
	}
	return userID, nil
}

// RequireUserFromGin extracts user claims from Gin context, returning error if not found
func RequireUserFromContext(c *gin.Context) (*auth.AirlockJWTClaimsV1, error) {
	user, exists := GetUserFromContext(c)
	if !exists {
		return nil, errors.New("user not found in context")
	}
	return user, nil
}
