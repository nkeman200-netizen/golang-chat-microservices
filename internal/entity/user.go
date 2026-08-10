package entity

import "time"

type User struct {
	ID     	  uint64  `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Password  string  `json:"-"`
	Role  string  `json:"role"`
	AvatarURL *string `json:"avatar_url"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
}