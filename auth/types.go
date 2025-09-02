package auth

import "github.com/golang-jwt/jwt/v5"

// JWTClaims represents the custom claims structure for airlock JWT tokens
type AirlockJWTClaimsV1 struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}
