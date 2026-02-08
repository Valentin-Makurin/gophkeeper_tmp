package auth

import (
	"crypto/sha256"
)

func GenerateConsistentHash(password string) []byte {
	hash := sha256.Sum256([]byte(password))
	return hash[:]
}
