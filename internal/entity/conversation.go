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

type ConversationCreatedEvent struct{
	EventID string `json:"event_id"`
	Tipe string `json:"type"`
	Name *string `json:"name"` //kalo bikn group, userid nya kan ga pasti cuma dua, gimana ya? aku ingetnya pake ...args
	IDs []uint64 `json:"ids"`
	Timestamp time.Time `json:"timestamp"`
}