package service

import (
	"strings"

	"github.com/GanisSayogyo/gym-management-system/app/model"
)

const (
	maxLoginUsernameLength = 100
	// bcrypt hanya memakai 72 byte pertama password.
	maxPasswordBytes = 72
)

// ValidateLogin memeriksa bentuk input login saja. Sengaja tidak memeriksa
// kekuatan password: itu urusan saat password dibuat, bukan saat login.
func ValidateLogin(req model.LoginRequest) map[string]string {
	errs := make(map[string]string)

	username := strings.TrimSpace(req.Username)

	switch {
	case username == "":
		errs["username"] = "username wajib diisi"
	case len(username) > maxLoginUsernameLength:
		errs["username"] = "username terlalu panjang"
	}

	switch {
	case req.Password == "":
		errs["password"] = "password wajib diisi"
	case len(req.Password) > maxPasswordBytes:
		errs["password"] = "password terlalu panjang"
	}

	return errs
}
