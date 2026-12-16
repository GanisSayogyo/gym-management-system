package service

import (
	"strings"
	"testing"

	"github.com/GanisSayogyo/gym-management-system/app/model"
)

func strPtr(s string) *string { return &s }

func TestValidateCreateMember(t *testing.T) {
	cases := []struct {
		name      string
		req       model.CreateMemberRequest
		wantField []string
	}{
		{
			name: "valid tanpa phone dan address",
			req:  model.CreateMemberRequest{Name: "Budi", Email: "budi@mail.com"},
		},
		{
			name: "valid dengan phone internasional",
			req: model.CreateMemberRequest{
				Name: "Budi", Email: "budi@mail.com", Phone: strPtr("+62 812-3456-7890"),
			},
		},
		{
			name:      "name dan email kosong",
			req:       model.CreateMemberRequest{Name: "   ", Email: ""},
			wantField: []string{"name", "email"},
		},
		{
			name:      "nama lebih dari 100 karakter",
			req:       model.CreateMemberRequest{Name: strings.Repeat("a", 101), Email: "a@b.com"},
			wantField: []string{"name"},
		},
		{
			name: "nama tepat 100 karakter lolos",
			req:  model.CreateMemberRequest{Name: strings.Repeat("a", 100), Email: "a@b.com"},
		},
		{
			name:      "format email salah",
			req:       model.CreateMemberRequest{Name: "Budi", Email: "budi-at-mail"},
			wantField: []string{"email"},
		},
		{
			name:      "email dengan display name ditolak",
			req:       model.CreateMemberRequest{Name: "Budi", Email: "Budi <budi@mail.com>"},
			wantField: []string{"email"},
		},
		{
			name:      "phone mengandung huruf",
			req:       model.CreateMemberRequest{Name: "Budi", Email: "a@b.com", Phone: strPtr("0812abc4567")},
			wantField: []string{"phone"},
		},
		{
			name:      "phone terlalu pendek",
			req:       model.CreateMemberRequest{Name: "Budi", Email: "a@b.com", Phone: strPtr("0812")},
			wantField: []string{"phone"},
		},
		{
			name:      "phone lebih dari 20 karakter",
			req:       model.CreateMemberRequest{Name: "Budi", Email: "a@b.com", Phone: strPtr(strings.Repeat("1", 21))},
			wantField: []string{"phone"},
		},
		{
			name: "phone kosong dianggap tidak diisi",
			req:  model.CreateMemberRequest{Name: "Budi", Email: "a@b.com", Phone: strPtr("  ")},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateCreateMember(tc.req)

			if len(errs) != len(tc.wantField) {
				t.Fatalf("jumlah error: harap %d, dapat %d (%v)", len(tc.wantField), len(errs), errs)
			}
			for _, field := range tc.wantField {
				if _, ok := errs[field]; !ok {
					t.Errorf("field %q seharusnya error, dapat %v", field, errs)
				}
			}
		})
	}
}

func TestValidateReplaceMember(t *testing.T) {
	valid := model.ReplaceMemberRequest{Name: "Siti", Email: "siti@mail.com"}
	if errs := ValidateReplaceMember(valid); len(errs) != 0 {
		t.Errorf("PUT valid seharusnya lolos, dapat %v", errs)
	}

	invalid := model.ReplaceMemberRequest{Name: "", Email: "salah"}
	errs := ValidateReplaceMember(invalid)
	if _, ok := errs["name"]; !ok {
		t.Errorf("name seharusnya error, dapat %v", errs)
	}
	if _, ok := errs["email"]; !ok {
		t.Errorf("email seharusnya error, dapat %v", errs)
	}
}

func TestMemberFromCreateNormalizesInput(t *testing.T) {
	member := MemberFromCreate(model.CreateMemberRequest{
		Name:    "  Budi  ",
		Email:   "  Budi@Mail.COM ",
		Phone:   strPtr("   "),
		Address: strPtr("  Jl. Mawar 1  "),
	})

	if member.Name != "Budi" {
		t.Errorf("nama seharusnya dirapikan, dapat %q", member.Name)
	}
	if member.Email != "budi@mail.com" {
		t.Errorf("email seharusnya huruf kecil dan dirapikan, dapat %q", member.Email)
	}
	if member.Phone != nil {
		t.Errorf("phone kosong seharusnya nil (NULL), dapat %q", *member.Phone)
	}
	if member.Address == nil || *member.Address != "Jl. Mawar 1" {
		t.Errorf("address seharusnya dirapikan, dapat %v", member.Address)
	}
}

func TestMemberFromReplaceKeepsIDAndNilsMissingFields(t *testing.T) {
	member := MemberFromReplace("id-123", model.ReplaceMemberRequest{
		Name: "Siti", Email: "siti@mail.com",
	})

	if member.ID != "id-123" {
		t.Errorf("ID seharusnya dari path, dapat %q", member.ID)
	}
	if member.Phone != nil || member.Address != nil {
		t.Error("phone dan address yang tidak dikirim pada PUT seharusnya nil")
	}
}