package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// GenerateToken genreates a random token of the specified length
func GenerateToken(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// GenerateStateToken generates the tokens used for the OAuth2 framework
func GenerateStateToken() string {
	return GenerateToken(32)
}

// HashToken generates a SHA256 checksum hash of provided token
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
