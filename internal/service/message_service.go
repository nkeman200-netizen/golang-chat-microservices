package service

import (
	"chat-core/internal/repository"
	"context"
	"errors"
	"strings"
)

type MessageService interface {
	CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error
}

type messageServiceImpl struct {
	megRepo repository.MessageRepository
}

func NewMessageServiceImp(megRepo repository.MessageRepository) MessageService {
	return &messageServiceImpl{megRepo: megRepo}
}

// CreateMessageTx implements [MessageService].
func (m *messageServiceImpl) CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error {
	body=strings.TrimSpace(body) //hapus spasi di awal atau di akhir, jadi clear
	if body==""{
		return errors.New("Body tidak boleh kosong")
	}
	return m.megRepo.CreateMessageTx(c,convID,senderID,body)
}
