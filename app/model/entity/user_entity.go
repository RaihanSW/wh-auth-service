package entity

import "time"

type User struct {
	UID         string     `json:"uid"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	RoleID      int        `json:"role_id"`
	RolesName   *string    `json:"roles_name,omitempty"`
	Password    string     `json:"-"`
	DateProcess *time.Time `json:"dateprocess,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   *string    `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at"`
	UpdatedBy   *string    `json:"updated_by"`
}
