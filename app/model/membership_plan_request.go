package model

type CreateMembershipPlanRequest struct {
	Name         string  `json:"name"`
	Price        int64   `json:"price"`
	DurationDays int     `json:"duration_days"`
	Description  *string `json:"description"`
	IsActive     *bool   `json:"is_active"`
}

type ReplaceMembershipPlanRequest struct {
	Name         string  `json:"name"`
	Price        int64   `json:"price"`
	DurationDays int     `json:"duration_days"`
	Description  *string `json:"description"`
	IsActive     *bool   `json:"is_active"`
}

type PatchMembershipPlanRequest struct {
	Name         *string `json:"name"`
	Price        *int64  `json:"price"`
	DurationDays *int    `json:"duration_days"`
	Description  *string `json:"description"`
	IsActive     *bool   `json:"is_active"`
}