package models

import (
	"time"
)

type Transaction struct {
	ID        int64     `json:"id" db:"id"`
	Type      string    `json:"type" db:"type" validate:"required,sale_type"`
	Category  string    `json:"category" db:"category" validate:"required,min=2,max=100"`
	Amount    float64   `json:"amount" db:"amount" validate:"required,positive"`
	Date      time.Time `json:"date" db:"date" validate:"required,not_future"`
	Note      string    `json:"note,omitempty" db:"note"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
