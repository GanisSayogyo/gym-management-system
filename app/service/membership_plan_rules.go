package service

import (
	"strings"
	"unicode/utf8"

	"github.com/GanisSayogyo/gym-management-system/app/model"
)

const maxPlanNameLength = 100

func ValidateCreatePlan(req model.CreateMembershipPlanRequest) map[string]string {
	return validatePlanFields(req.Name, req.Price, req.DurationDays)
}

func ValidateReplacePlan(req model.ReplaceMembershipPlanRequest) map[string]string {
	errs := validatePlanFields(req.Name, req.Price, req.DurationDays)

	if req.IsActive == nil {
		errs["is_active"] = "wajib diisi pada PUT"
	}

	return errs
}

func IsEmptyPlanPatch(req model.PatchMembershipPlanRequest) bool {
	return req.Name == nil &&
		req.Price == nil &&
		req.DurationDays == nil &&
		req.Description == nil &&
		req.IsActive == nil
}

func ApplyPlanPatch(
	current model.MembershipPlan, req model.PatchMembershipPlanRequest,
) (model.MembershipPlan, map[string]string) {
	updated := current

	if req.Name != nil {
		updated.Name = strings.TrimSpace(*req.Name)
	}
	if req.Price != nil {
		updated.Price = *req.Price
	}
	if req.DurationDays != nil {
		updated.DurationDays = *req.DurationDays
	}
	if req.Description != nil {
		updated.Description = req.Description
	}
	if req.IsActive != nil {
		updated.IsActive = *req.IsActive
	}

	errs := validatePlanFields(updated.Name, updated.Price, updated.DurationDays)
	if len(errs) > 0 {
		return current, errs
	}

	return updated, errs
}

func PlanFromCreate(req model.CreateMembershipPlanRequest) model.MembershipPlan {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	return model.MembershipPlan{
		Name:         strings.TrimSpace(req.Name),
		Price:        req.Price,
		DurationDays: req.DurationDays,
		Description:  req.Description,
		IsActive:     isActive,
	}
}

func PlanFromReplace(id string, req model.ReplaceMembershipPlanRequest) model.MembershipPlan {
	return model.MembershipPlan{
		ID:           id,
		Name:         strings.TrimSpace(req.Name),
		Price:        req.Price,
		DurationDays: req.DurationDays,
		Description:  req.Description,
		IsActive:     req.IsActive != nil && *req.IsActive,
	}
}

func validatePlanFields(name string, price int64, durationDays int) map[string]string {
	errs := map[string]string{}

	name = strings.TrimSpace(name)
	switch {
	case name == "":
		errs["name"] = "wajib diisi"
	case utf8.RuneCountInString(name) > maxPlanNameLength:
		errs["name"] = "maksimal 100 karakter"
	}

	if price <= 0 {
		errs["price"] = "harus lebih dari 0"
	}

	if durationDays <= 0 {
		errs["duration_days"] = "harus lebih dari 0"
	}

	return errs
}