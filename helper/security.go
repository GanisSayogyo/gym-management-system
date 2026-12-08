package helper

import "golang.org/x/crypto/bcrypt"

// HashPassword mengubah password teks biasa menjadi hash bcrypt.
// Salt dibuat otomatis dan disimpan di dalam hash itu sendiri.
func HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// CheckPassword membandingkan password teks biasa dengan hash yang tersimpan.
// Mengembalikan false untuk password salah maupun hash yang rusak,
// supaya pemanggil tidak perlu membedakan keduanya.
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
