package service

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// hashOrderToken returns the stored form of a guest order token: lowercase
// hex SHA-256 of the raw token string. The raw token is never stored.
func hashOrderToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// orderTokenMatches compares the hash of the raw token with the stored hash
// in constant time. An empty or malformed stored hash never matches.
func orderTokenMatches(rawToken, storedHash string) bool {
	if storedHash == "" {
		return false
	}

	computed := hashOrderToken(rawToken)
	if len(computed) != len(storedHash) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(computed), []byte(storedHash)) == 1
}
