package alchttp

import (
	"context"
	"errors"
	"net/http"

	auth "github.com/luna4dev/airlock-client/auth"
)

type contextKey string

const (
	UserContextKey contextKey = "user"
)

// AuthMiddleware returns an HTTP middleware that validates JWT tokens
func NewAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		tokenString, err := auth.ExtractTokenFromHeader(authHeader)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Validate token
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Add user info to request context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		r = r.WithContext(ctx)

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// GetUserFromContext extracts user claims from request context
func GetUserFromContext(ctx context.Context) (*auth.AirlockJWTClaimsV1, bool) {
	claims, ok := ctx.Value(UserContextKey).(*auth.AirlockJWTClaimsV1)
	return claims, ok
}

// GetUserID extracts just the user ID from request context
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	claims, ok := GetUserFromContext(ctx)
	if !ok || claims == nil {
		return "", false
	}
	return claims.Subject, true
}

// RequireUserID extracts user ID from context, returning error if not found
func RequireUserIDFromContext(ctx context.Context) (string, error) {
	userID, exists := GetUserIDFromContext(ctx)
	if !exists {
		return "", errors.New("user not found in context")
	}
	return userID, nil
}

// RequireUser extracts user claims from context, returning error if not found
func RequireUserFromContext(ctx context.Context) (*auth.AirlockJWTClaimsV1, error) {
	user, exists := GetUserFromContext(ctx)
	if !exists {
		return nil, errors.New("user not found in context")
	}
	return user, nil
}
