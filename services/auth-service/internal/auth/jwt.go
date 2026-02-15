package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"hlthompson.dev/audio-archive-auth/internal/config"
)

type AccessTokenClaims struct {
	jwt.RegisteredClaims
}

type RefreshTokenClaims struct {
	SessionID string `json:"session_id"`
	jwt.RegisteredClaims
}

// JWTService issues, and validates jwt web tokens
type JWTService struct {
	Secret          []byte
	Issuer          string
	AccessTokenTtl  time.Duration
	RefreshTokenTtl time.Duration
}

func NewJWTService(secret string, issuer string, config config.Config) *JWTService {
	return &JWTService{
		Secret:          []byte(secret),
		Issuer:          issuer,
		AccessTokenTtl:  time.Duration(config.AccessTokenLifetime),
		RefreshTokenTtl: time.Duration(config.RefreshTokenLifetime),
	}
}

// RefreshTokens generates a new pair of refresh and access tokens
func (s *JWTService) RefreshTokens(subject string, sessionID string) (string, string, error) {
	accessToken, err := s.generateAccessToken(subject, s.AccessTokenTtl)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.generateRefreshToken(subject, s.RefreshTokenTtl, sessionID)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

// GenerateAccessToken generates an access token for a specific subject and time to live
func (s *JWTService) generateAccessToken(subject string, ttl time.Duration) (string, error) {
	now := time.Now()

	claims := &AccessTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    s.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.Secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, nil
}

// GenerateRefreshToken generates a refresh token for a specific subject and time to live
func (s *JWTService) generateRefreshToken(subject string, ttl time.Duration, sessionID string) (string, error) {
	now := time.Now()

	claims := &RefreshTokenClaims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    s.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.Secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return tokenString, nil
}

// ValidateAccessToken validates the specified jwt token.
//
// Performs a stateless validation to check the validity of the jwt token itself
func (s *JWTService) ValidateAccessToken(tokenString string) (AccessTokenClaims, error) {
	var claims AccessTokenClaims
	if err := s.parseToken(tokenString, &claims); err != nil {
		return AccessTokenClaims{}, err
	}
	return claims, nil
}

// ValidateAccessToken validates the specified jwt token.
//
// Performs a stateless validation to check the validity of the jwt token itself
func (s *JWTService) ValidateRefreshToken(tokenString string) (RefreshTokenClaims, error) {
	var claims RefreshTokenClaims
	if err := s.parseToken(tokenString, &claims); err != nil {
		return RefreshTokenClaims{}, err
	}
	return claims, nil
}

// parseToken is a helper method to check the validity of a jwt
//
// Only returns an error.
func (s *JWTService) parseToken(tokenString string, claims jwt.Claims) error {
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.Secret, nil
	})

	if err != nil {
		return fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return fmt.Errorf("invalid token")
	}

	return nil
}
