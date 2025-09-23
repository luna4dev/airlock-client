package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrMissingToken    = errors.New("missing authorization token")
	ErrInvalidToken    = errors.New("invalid token format")
	ErrTokenValidation = errors.New("token validation failed")
)

// ValidateToken parses and validates a JWT token string
func ValidateToken(tokenString string) (*AirlockJWTClaimsV1, error) {
	// Get JWT secret from environment
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET environment variable not set")
	}

	// Parse token with custom claims
	token, err := jwt.ParseWithClaims(tokenString, &AirlockJWTClaimsV1{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenValidation, err)
	}

	// Check if token is valid and extract claims
	if claims, ok := token.Claims.(*AirlockJWTClaimsV1); ok && token.Valid {
		// Verify issuer
		expectedIssuer := os.Getenv("JWT_ISSUER")
		if expectedIssuer == "" {
			return nil, errors.New("JWT_ISSUER environment variable not set")
		}
		if claims.Issuer != expectedIssuer {
			return nil, fmt.Errorf("%w: invalid issuer", ErrTokenValidation)
		}
		return claims, nil
	}

	return nil, ErrTokenValidation
}

// ExtractTokenFromHeader extracts JWT token from Authorization header
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", ErrMissingToken
	}

	// Check for "Bearer " prefix
	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authHeader, bearerPrefix) {
		return "", ErrInvalidToken
	}

	// Extract token part
	token := strings.TrimPrefix(authHeader, bearerPrefix)
	if token == "" {
		return "", ErrInvalidToken
	}

	return token, nil
}
