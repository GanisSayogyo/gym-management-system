package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
)

const authTestSecret = "secret-tes-auth-minimal-32-karakter!!!"

type fakeUserRepo struct {
	repository.UserRepository // method lain nil: dipanggil = panic, tandanya salah pakai

	user        model.User
	err         error
	gotUsername string
}

func (f *fakeUserRepo) FindByUsername(_ context.Context, username string) (model.User, error) {
	f.gotUsername = username

	return f.user, f.err
}

func newAuthTestService(t *testing.T, repo *fakeUserRepo) *AuthService {
	t.Helper()

	return NewAuthService(repo, authTestSecret, time.Hour)
}

func mustHash(t *testing.T, plain string) string {
	t.Helper()

	hash, err := helper.HashPassword(plain)
	if err != nil {
		t.Fatal(err)
	}

	return hash
}

func TestAuthenticateSuccess(t *testing.T) {
	repo := &fakeUserRepo{user: model.User{
		ID: "u-1", Username: "admin", Role: "admin", PasswordHash: mustHash(t, "rahasia"),
	}}

	res, err := newAuthTestService(t, repo).authenticate(
		context.Background(), model.LoginRequest{Username: "  admin  ", Password: "rahasia"})
	if err != nil {
		t.Fatalf("login seharusnya berhasil: %v", err)
	}

	if repo.gotUsername != "admin" {
		t.Errorf("username seharusnya di-trim, dapat %q", repo.gotUsername)
	}

	claims, err := helper.ParseToken(authTestSecret, res.Token)
	if err != nil {
		t.Fatalf("token tidak valid: %v", err)
	}

	if claims.UserID != "u-1" || claims.Role != "admin" {
		t.Errorf("claims salah: %+v", claims)
	}

	if !res.ExpiresAt.After(time.Now()) {
		t.Error("expires_at seharusnya di masa depan")
	}
}

func TestAuthenticateWrongPassword(t *testing.T) {
	repo := &fakeUserRepo{user: model.User{
		ID: "u-1", Role: "admin", PasswordHash: mustHash(t, "rahasia"),
	}}

	_, err := newAuthTestService(t, repo).authenticate(
		context.Background(), model.LoginRequest{Username: "admin", Password: "salah"})

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("want ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthenticateUnknownUser(t *testing.T) {
	repo := &fakeUserRepo{err: repository.ErrNotFound}

	_, err := newAuthTestService(t, repo).authenticate(
		context.Background(), model.LoginRequest{Username: "hantu", Password: "apa-saja"})

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("user tak ada harus sama persis dengan password salah, got %v", err)
	}
}

func TestAuthenticateRepositoryFailureIsNotCredentialError(t *testing.T) {
	dbErr := errors.New("koneksi database putus")
	repo := &fakeUserRepo{err: dbErr}

	_, err := newAuthTestService(t, repo).authenticate(
		context.Background(), model.LoginRequest{Username: "admin", Password: "x"})

	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("error database tidak boleh disamarkan jadi 'password salah' (401)")
	}

	if !errors.Is(err, dbErr) {
		t.Errorf("error asli seharusnya diteruskan, got %v", err)
	}
}
