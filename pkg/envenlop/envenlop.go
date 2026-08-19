package envenlop

import "encoding/json"

type EnvelopePattern[T any] struct {
	Type           string `json:"type"`
	ConversationID uint64 `json:"conversation_id"`
	Data           T      `json:"data"` // Tipe 'any' membuatnya bisa diisi struct apa saja
}

func UnmarshalGeneric[T any](raw json.RawMessage) (T, error) {
	var val T
	err := json.Unmarshal(raw, &val)
	return val, err
}

type ErrEnvenlopData struct {
	EventID string `json:"event_id"`
	UserID  uint64 `json:"user_id"`
	Message string `json:"message"`
}