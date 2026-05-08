package models

import "time"

type Transaction struct {
	ID          string    `json:"id,omitempty"`
	CreatedAt   time.Time `json:"createdat,omitempty"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
}

type CreateTransactionRequest struct {
	Amount      float64 `json:"amount" binding:"required"`
	Type        string  `json:"type" binding:"required,oneof=withdraw deposit"`
	Category    string  `json:"category" binding:"required"`
	Description string  `json:"description"`
}
