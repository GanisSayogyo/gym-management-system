package config

import (
	"strings"
	"testing"
	"time"
)

const validSecret = "secret-untuk-tes-minimal-32-karakter!!"

func TestLoadJWTMissingSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	if _, err := LoadJWT(); err == nil {
		t.Fatal("secret kosong seharusnya ditolak")
	}
}

func TestLoadJWTShortSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("a", 31))

	if _, err := LoadJWT(); err == nil {
		t.Fatal("secret 31 karakter seharusnya ditolak")
	}
}

func TestLoadJWTDefaultTTL(t *testing.T) {
	t.Setenv("JWT_SECRET", validSecret)
	t.Setenv("JWT_TTL_MINUTES", "")

	cfg, err := LoadJWT()
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}

	if cfg.TTL != 60*time.Minute {
		t.Errorf("TTL bawaan seharusnya 60 menit, dapat %v", cfg.TTL)
	}
}

func TestLoadJWTCustomTTL(t *testing.T) {
	t.Setenv("JWT_SECRET", validSecret)
	t.Setenv("JWT_TTL_MINUTES", "15")

	cfg, err := LoadJWT()
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}

	if cfg.TTL != 15*time.Minute || cfg.Secret != validSecret {
		t.Errorf("konfigurasi salah: %+v", cfg)
	}
}

func TestLoadJWTInvalidTTL(t *testing.T) {
	t.Setenv("JWT_SECRET", validSecret)

	for _, v := range []string{"abc", "0", "-5"} {
		t.Setenv("JWT_TTL_MINUTES", v)

		if _, err := LoadJWT(); err == nil {
			t.Errorf("JWT_TTL_MINUTES=%q seharusnya ditolak", v)
		}
	}
}
