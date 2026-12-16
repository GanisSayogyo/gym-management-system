package service

import (
	"strings"
	"testing"

	"github.com/GanisSayogyo/gym-management-system/app/model"
)

func TestValidateLogin(t *testing.T) {
	tests := []struct {
		name       string
		req        model.LoginRequest
		wantFields []string
	}{
		{"valid", model.LoginRequest{Username: "admin", Password: "rahasia"}, nil},
		{"username kosong", model.LoginRequest{Username: "", Password: "x"}, []string{"username"}},
		{"username spasi saja", model.LoginRequest{Username: "   ", Password: "x"}, []string{"username"}},
		{"password kosong", model.LoginRequest{Username: "admin", Password: ""}, []string{"password"}},
		{"keduanya kosong", model.LoginRequest{}, []string{"username", "password"}},
		{"username terlalu panjang", model.LoginRequest{Username: strings.Repeat("a", 101), Password: "x"}, []string{"username"}},
		{"password 72 byte masih boleh", model.LoginRequest{Username: "admin", Password: strings.Repeat("a", 72)}, nil},
		{"password 73 byte ditolak", model.LoginRequest{Username: "admin", Password: strings.Repeat("a", 73)}, []string{"password"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateLogin(tt.req)

			if len(errs) != len(tt.wantFields) {
				t.Fatalf("jumlah error = %d (%v), want %d", len(errs), errs, len(tt.wantFields))
			}

			for _, f := range tt.wantFields {
				if _, ok := errs[f]; !ok {
					t.Errorf("field %q seharusnya error, dapat %v", f, errs)
				}
			}
		})
	}
}
