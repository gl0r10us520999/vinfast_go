package models

import "time"

type Lead struct {
	ID        int       `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CarModel  string    `json:"car_model"`
	CreatedAt time.Time `json:"created_at"`
}
