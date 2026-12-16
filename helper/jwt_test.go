package helper

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "secret-untuk-tes-minimal-32-karakter!!"

func TestGenerateAndParseToken(t *testing.T) {
	token, err := GenerateToken(testSecret, "user-1", "admin", time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	claims, err := ParseToken(testSecret, token)
	if err != nil {
		t.Fatalf("ParseToken error: %v", err)
	}

	if claims.UserID != "user-1" || claims.Role != "admin" {
		t.Errorf("claims salah: %+v", claims)
	}
}

func TestGenerateTokenRejectsWeakSecretAndBadTTL(t *testing.T) {
	if _, err := GenerateToken("pendek", "u", "admin", time.Hour); err != ErrWeakSecret {
		t.Errorf("want ErrWeakSecret, got %v", err)
	}

	if _, err := GenerateToken(testSecret, "u", "admin", 0); err != ErrInvalidTTL {
		t.Errorf("want ErrInvalidTTL, got %v", err)
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	token, _ := GenerateToken(testSecret, "user-1", "admin", time.Hour)

	if _, err := ParseToken("secret-lain-yang-juga-32-karakter!!!!", token); err != ErrInvalidToken {
		t.Errorf("want ErrInvalidToken, got %v", err)
	}
}

func TestParseTokenExpired(t *testing.T) {
	claims := Claims{
		UserID: "user-1",
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ParseToken(testSecret, token); err != ErrInvalidToken {
		t.Errorf("token kedaluwarsa seharusnya ditolak, got %v", err)
	}
}

func TestParseTokenTamperedPayload(t *testing.T) {
	memberToken, _ := GenerateToken(testSecret, "user-1", "member", time.Hour)
	adminToken, _ := GenerateToken(testSecret, "user-1", "admin", time.Hour)

	m := strings.Split(memberToken, ".")
	a := strings.Split(adminToken, ".")

	// payload admin + tanda tangan milik token member = pemalsuan role
	forged := m[0] + "." + a[1] + "." + m[2]

	if _, err := ParseToken(testSecret, forged); err != ErrInvalidToken {
		t.Errorf("token dengan payload dipalsukan seharusnya ditolak, got %v", err)
	}
}

func TestParseTokenAlgNoneRejected(t *testing.T) {
	claims := Claims{
		UserID: "user-1",
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ParseToken(testSecret, token); err != ErrInvalidToken {
		t.Errorf("token alg=none seharusnya ditolak, got %v", err)
	}
}

func TestParseTokenGarbage(t *testing.T) {
	if _, err := ParseToken(testSecret, "bukan.token.jwt"); err != ErrInvalidToken {
		t.Errorf("want ErrInvalidToken, got %v", err)
	}
}
