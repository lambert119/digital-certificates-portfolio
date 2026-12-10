package security

import "testing"

func TestHashPassword(t *testing.T) {
	password := "TestPassword123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == password {
		t.Fatal("password was not hashed")
	}

	if !VerifyPassword(password, hash) {
		t.Fatal("valid password was rejected")
	}

	if VerifyPassword("WrongPassword", hash) {
		t.Fatal("invalid password was accepted")
	}
}

func TestPasswordSalt(t *testing.T) {
	password := "TestPassword123"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatal("password hashes must be different")
	}
}

func TestInvalidPasswordHash(t *testing.T) {
	hashes := []string{
		"",
		"invalid",
		"$argon2id$v=19",
		"$argon2id$v=19$m=0,t=0,p=0$abc$abc",
		"$argon2id$v=19$m=65536,t=3,p=4$abc$abc",
	}

	for _, hash := range hashes {
		if VerifyPassword("TestPassword123", hash) {
			t.Fatalf("invalid hash was accepted: %s", hash)
		}
	}
}

func TestEmptyPassword(t *testing.T) {
	if _, err := HashPassword(""); err == nil {
		t.Fatal("empty password was accepted")
	}
}

//с тестированием на GO ещё не разбирался, делал через гпт


