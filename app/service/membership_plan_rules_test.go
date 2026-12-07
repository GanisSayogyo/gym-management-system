package service

import (
	"strings"
	"testing"

	"github.com/GanisSayogyo/gym-management-system/app/model"
)

func TestValidateCreatePlan(t *testing.T) {
	cases := []struct {
		name      string
		req       model.CreateMembershipPlanRequest
		wantField []string
	}{
		{
			name: "valid",
			req:  model.CreateMembershipPlanRequest{Name: "Bulanan", Price: 150000, DurationDays: 30},
		},
		{
			name:      "semua field salah",
			req:       model.CreateMembershipPlanRequest{Name: "   ", Price: 0, DurationDays: -1},
			wantField: []string{"name", "price", "duration_days"},
		},
		{
			name:      "nama lebih dari 100 karakter",
			req:       model.CreateMembershipPlanRequest{Name: strings.Repeat("a", 101), Price: 1, DurationDays: 1},
			wantField: []string{"name"},
		},
		{
			name: "nama tepat 100 karakter lolos",
			req:  model.CreateMembershipPlanRequest{Name: strings.Repeat("a", 100), Price: 1, DurationDays: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateCreatePlan(tc.req)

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

func TestValidateReplacePlan(t *testing.T) {
	active := true

	valid := model.ReplaceMembershipPlanRequest{
		Name: "Tahunan", Price: 1500000, DurationDays: 365, IsActive: &active,
	}
	if errs := ValidateReplacePlan(valid); len(errs) != 0 {
		t.Errorf("PUT lengkap seharusnya lolos, dapat %v", errs)
	}

	missingActive := valid
	missingActive.IsActive = nil
	errs := ValidateReplacePlan(missingActive)
	if _, ok := errs["is_active"]; !ok {
		t.Errorf("is_active wajib pada PUT, dapat %v", errs)
	}
}

func TestApplyPlanPatch(t *testing.T) {
	initial := model.MembershipPlan{
		ID: "p1", Name: "Bulanan", Price: 150000, DurationDays: 30, IsActive: true,
	}

	t.Run("hanya is_active berubah", func(t *testing.T) {
		inactive := false

		result, errs := ApplyPlanPatch(initial, model.PatchMembershipPlanRequest{IsActive: &inactive})

		if len(errs) != 0 {
			t.Fatalf("tidak seharusnya ada error: %v", errs)
		}
		if result.IsActive {
			t.Error("is_active seharusnya berubah menjadi false")
		}
		if result.Name != "Bulanan" || result.Price != 150000 {
			t.Error("field yang tidak dikirim seharusnya tidak berubah")
		}
	})

	t.Run("nilai tidak valid mengembalikan data lama", func(t *testing.T) {
		badPrice := int64(-5)

		result, errs := ApplyPlanPatch(initial, model.PatchMembershipPlanRequest{Price: &badPrice})

		if _, ok := errs["price"]; !ok {
			t.Fatalf("price seharusnya error, dapat %v", errs)
		}
		if result.Price != initial.Price {
			t.Error("data lama seharusnya dikembalikan utuh saat validasi gagal")
		}
	})
}

func TestIsEmptyPlanPatch(t *testing.T) {
	if !IsEmptyPlanPatch(model.PatchMembershipPlanRequest{}) {
		t.Error("PATCH tanpa field seharusnya dianggap kosong")
	}

	name := "Baru"
	if IsEmptyPlanPatch(model.PatchMembershipPlanRequest{Name: &name}) {
		t.Error("PATCH dengan satu field seharusnya tidak kosong")
	}
}

func TestPlanFromCreateDefaultsToActive(t *testing.T) {
	plan := PlanFromCreate(model.CreateMembershipPlanRequest{
		Name: "  Bulanan  ", Price: 1, DurationDays: 1,
	})

	if !plan.IsActive {
		t.Error("paket baru tanpa is_active seharusnya aktif")
	}
	if plan.Name != "Bulanan" {
		t.Errorf("nama seharusnya dirapikan, dapat %q", plan.Name)
	}
}