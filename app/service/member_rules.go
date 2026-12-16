package service

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/GanisSayogyo/gym-management-system/app/model"
)

const (
	maxMemberNameLength  = 100
	maxMemberEmailLength = 100
	maxMemberPhoneLength = 20
	minMemberPhoneDigits = 8
)

func ValidateCreateMember(req model.CreateMemberRequest) map[string]string {
	return validateMemberFields(req.Name, req.Email, req.Phone)
}

func ValidateReplaceMember(req model.ReplaceMemberRequest) map[string]string {
	return validateMemberFields(req.Name, req.Email, req.Phone)
}

func MemberFromCreate(req model.CreateMemberRequest) model.Member {
	return model.Member{
		Name:    strings.TrimSpace(req.Name),
		Email:   normalizeEmail(req.Email),
		Phone:   normalizeOptional(req.Phone),
		Address: normalizeOptional(req.Address),
	}
}

func MemberFromReplace(id string, req model.ReplaceMemberRequest) model.Member {
	return model.Member{
		ID:      id,
		Name:    strings.TrimSpace(req.Name),
		Email:   normalizeEmail(req.Email),
		Phone:   normalizeOptional(req.Phone),
		Address: normalizeOptional(req.Address),
	}
}

func validateMemberFields(name, email string, phone *string) map[string]string {
	errs := map[string]string{}

	name = strings.TrimSpace(name)
	switch {
	case name == "":
		errs["name"] = "wajib diisi"
	case utf8.RuneCountInString(name) > maxMemberNameLength:
		errs["name"] = "maksimal 100 karakter"
	}

	email = normalizeEmail(email)
	switch {
	case email == "":
		errs["email"] = "wajib diisi"
	case utf8.RuneCountInString(email) > maxMemberEmailLength:
		errs["email"] = "maksimal 100 karakter"
	case !isValidEmail(email):
		errs["email"] = "format email tidak valid"
	}

	if p := normalizeOptional(phone); p != nil {
		if message := validatePhone(*p); message != "" {
			errs["phone"] = message
		}
	}

	return errs
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeOptional(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func isValidEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)

	return err == nil && parsed.Address == email
}

func validatePhone(phone string) string {
	if utf8.RuneCountInString(phone) > maxMemberPhoneLength {
		return "maksimal 20 karakter"
	}

	digits := 0

	for i, r := range phone {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '+' && i == 0:
		case r == ' ' || r == '-':
		default:
			return "hanya boleh berisi angka, spasi, tanda -, dan + di awal"
		}
	}

	if digits < minMemberPhoneDigits {
		return "minimal 8 digit angka"
	}

	return ""
}