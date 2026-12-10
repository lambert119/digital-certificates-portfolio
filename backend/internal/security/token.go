package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const tokenLength = 32

func GenerateToken() (string, error) {
	data := make([]byte, tokenLength)

	if _, err := rand.Read(data); err != nil {
		return "", err
	}

	return hex.EncodeToString(data), nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return hex.EncodeToString(hash[:])
}
