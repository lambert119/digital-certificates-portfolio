package security

import (
	"encoding/hex"
	"testing"
)

func TestGenerateToken(t *testing.T) {
	token, err := GenerateToken()
	if err != nil {
		t.Fatal(err)
	}

	if len(token) != 64 {
		t.Fatal("invalid token length")
	}

	if _, err := hex.DecodeString(token); err != nil {
		t.Fatal("invalid token format")
	}
}

func TestTokenUniqueness(t *testing.T) {
	tokens := make(map[string]bool)

	for i := 0; i < 100; i++ {
		token, err := GenerateToken()
		if err != nil {
			t.Fatal(err)
		}

		if tokens[token] {
			t.Fatal("duplicate token generated")
		}

		tokens[token] = true
	}
}

func TestHashToken(t *testing.T) {
	token := "abc"

	expected := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	hash := HashToken(token)

	if hash != expected {
		t.Fatal("invalid token hash")
	}
}

func TestDifferentTokenHashes(t *testing.T) {
	first := HashToken("first-token")
	second := HashToken("second-token")

	if first == second {
		t.Fatal("different tokens have identical hashes")
	}
}

//с тестами на GO не разбирался, делал с чат гпт
