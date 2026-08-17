package entity

import "time"

type Message struct {
	ID             uint64    `json:"id"`
	ConversationID uint64    `json:"conversation_id"`
	SenderID         uint64    `json:"sender_id"`
	Body         string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type MessageCreatedEvent struct{
	EventID string `json:"event_id"`
	ConversationID uint64    `json:"conversation_id"`
	SenderID         uint64    `json:"sender_id"`
	Body         string    `json:"body"`
	Timestamp time.Time `json:"timestamp"`
}