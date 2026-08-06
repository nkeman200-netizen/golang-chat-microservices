package entity

import "time"

type Conversation struct {
	ID            uint64  `json:"id"`
	Type          string  `json:"type"`
	Name          *string  `json:"name"`
	AvatarURL     *string `json:"avatar_url"`
	LastMessageAt time.Time    `json:"last_message_at"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}