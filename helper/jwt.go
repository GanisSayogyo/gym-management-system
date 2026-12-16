package helper

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// minSecretLength adalah panjang minimum secret HS256 (32 byte = 256 bit).
const minSecretLength = 32

var (
	ErrInvalidToken = errors.New("token tidak valid")
	ErrWeakSecret   = errors.New("JWT secret minimal 32 karakter")
	ErrInvalidTTL   = errors.New("masa berlaku token harus lebih dari nol")
)

// Claims adalah isi token: siapa penggunanya dan apa rolenya.
type Claims struct {
	UserID string `json:"uid"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken membuat token JWT bertanda tangan HS256 dengan masa berlaku ttl.
func GenerateToken(secret, userID, role string, ttl time.Duration) (string, error) {
	if len(secret) < minSecretLength {
		return "", ErrWeakSecret
	}

	if ttl <= 0 {
		return "", ErrInvalidTTL
	}

	now := time.Now()

	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken memeriksa tanda tangan, algoritma, dan masa berlaku token.
// Semua kegagalan dikembalikan sebagai ErrInvalidToken supaya penyebab
// tidak bocor ke klien.
func ParseToken(secret, tokenString string) (*Claims, error) {
	if len(secret) < minSecretLength {
		return nil, ErrWeakSecret
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.UserID == "" || claims.Role == "" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
