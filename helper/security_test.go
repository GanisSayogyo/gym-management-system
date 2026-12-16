package helper

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("rahasia123")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}

	if hash == "rahasia123" {
		t.Fatal("hash tidak boleh sama dengan password asli")
	}

	if !CheckPassword(hash, "rahasia123") {
		t.Error("password benar seharusnya lolos")
	}

	if CheckPassword(hash, "salah") {
		t.Error("password salah seharusnya ditolak")
	}
}

func TestHashPasswordUsesRandomSalt(t *testing.T) {
	h1, _ := HashPassword("sama")
	h2, _ := HashPassword("sama")

	if h1 == h2 {
		t.Error("dua hash dari password yang sama seharusnya berbeda karena salt acak")
	}
}

func TestCheckPasswordInvalidHash(t *testing.T) {
	if CheckPassword("bukan-hash-bcrypt", "apa-saja") {
		t.Error("hash tidak valid seharusnya mengembalikan false")
	}
}
