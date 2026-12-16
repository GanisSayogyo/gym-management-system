package model

import "time"

type StatusRequest struct {
	Status string `json:"status"`
}

type CreateMembershipRequest struct {
	MemberID  string `json:"member_id"`
	PlanID    string `json:"plan_id"`
	StartDate string `json:"start_date"`
}

type CreatePaymentRequest struct {
	MembershipID  string `json:"membership_id"`
	Amount        int64  `json:"amount"`
	PaymentMethod string `json:"payment_method"`
	Status        string `json:"status"`
}

type TrainerRequest struct {
	UserID         string  `json:"user_id"`
	Specialization *string `json:"specialization"`
	Phone          *string `json:"phone"`
}

type TrainingScheduleRequest struct {
	MemberID  string    `json:"member_id"`
	TrainerID string    `json:"trainer_id"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	Notes     *string   `json:"notes"`
}

type CheckInRequest struct {
	MemberID string `json:"member_id"`
}

type TrainingScheduleDetail struct {
	TrainingSchedule
	Member TrainingMember `json:"member"`
}

type TrainingMember struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
