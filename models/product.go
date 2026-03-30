package models

import "time"

type Product struct {
	ID         uint    `json:"id"`
	Pro_name   string  `json:"pro_name"`
	Price      float64 `json:"price"`
	Quantity   int     `json:"quantity"`
	Category   string  `json:"category"`
	Created_at time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updatedAt"`
}