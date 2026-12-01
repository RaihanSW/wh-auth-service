package entity

import "time"

type Role struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	DateProcess *time.Time `json:"dateprocess,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   *string    `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at"`
	UpdatedBy   *string    `json:"updated_by"`
}
