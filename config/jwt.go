package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	minJWTSecretLength   = 32
	defaultJWTTTLMinutes = 60
)

// JWTConfig menampung pengaturan token autentikasi.
type JWTConfig struct {
	Secret string
	TTL    time.Duration
}

// LoadJWT membaca JWT_SECRET dan JWT_TTL_MINUTES dari environment.
// Secret tidak punya nilai bawaan: kalau kosong atau pendek, aplikasi
// harus berhenti daripada berjalan dengan kunci yang lemah.
func LoadJWT() (JWTConfig, error) {
	secret := GetEnv("JWT_SECRET", "")
	if len(secret) < minJWTSecretLength {
		return JWTConfig{}, errors.New("JWT_SECRET wajib diisi minimal 32 karakter")
	}

	minutes, err := strconv.Atoi(GetEnv("JWT_TTL_MINUTES", strconv.Itoa(defaultJWTTTLMinutes)))
	if err != nil || minutes <= 0 {
		return JWTConfig{}, fmt.Errorf("JWT_TTL_MINUTES harus bilangan bulat positif")
	}

	return JWTConfig{
		Secret: secret,
		TTL:    time.Duration(minutes) * time.Minute,
	}, nil
}
