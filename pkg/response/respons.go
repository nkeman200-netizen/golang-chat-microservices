package response

import (
	"encoding/json"
	"net/http"
	"time"
)

type APIRespons struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ParticipantsRepons struct{
	UserID         uint64    `json:"user_id"`
}

type ConversationRespons struct{
	ID uint64 `json:"id"`
	Type string `json:"type"`
	DisplayName string `json:"display_name"`
	DisplayAvatar *string `json:"display_avatar"`
	SenderID *uint64 `json:"sender_id"`
	LastMessageText *string `json:"last_message_text"`
	LastMessageAt time.Time `json:"last_message_at"`
}

type AnalyticConversationRespons struct{
	ID uint64 `json:"id"`
	DisplayName string `json:"display_name"`
	CountMessage int `json:"count"`
}

type UserGrowthAndAdoptionRespons struct{
	TotalUsers int `json:"total_users"`
	ActiveUsers int `json:"active_users"`
}

type MessageRespons struct {
	ID             uint64    `json:"id"`
	SenderID         uint64    `json:"sender_id"`
	Body         string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func Success(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIRespons{
		Status: "success",
		Message: msg,
		Data: data,
	})
}
func Error(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIRespons{
		Status: "error",
		Message: msg,
	})
}
