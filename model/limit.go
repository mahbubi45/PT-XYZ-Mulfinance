package model

import "time"

type CustomerLimit struct {
	ID              uint64    `json:"id"`
	CustomerID      uint64    `json:"customer_id"`
	TenorMonths     int       `json:"tenor_months"`
	LimitAmount     float64   `json:"limit_amount"`
	UsedAmount      float64   `json:"used_amount"`
	RemainingAmount float64   `json:"remaining_amount"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateLimitRequest struct {
	CustomerID  uint64  `json:"customer_id"`
	TenorMonths int     `json:"tenor_months"`
	LimitAmount float64 `json:"limit_amount"`
}

type UpdateLimitRequest struct {
	LimitAmount float64 `json:"limit_amount"`
}
