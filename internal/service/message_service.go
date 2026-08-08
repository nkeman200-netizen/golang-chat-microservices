package service

import (
	"chat-core/internal/repository"
	"chat-core/pkg/response"
	"context"
	"errors"
	"strings"
)

type MessageService interface {
	CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error
	GetMessage(c context.Context,cursorID *uint64,limit *int,userID uint64, convID uint64) ([]response.MessageRespons, error)
}

type messageServiceImpl struct {
	megRepo repository.MessageRepository
	convRepo repository.ConversationRepository
}

func NewMessageServiceImp(megRepo repository.MessageRepository,convRepo repository.ConversationRepository) MessageService {
	return &messageServiceImpl{megRepo: megRepo,convRepo: convRepo}
}

// GetMessage implements [MessageService].
func (m *messageServiceImpl) GetMessage(c context.Context,cursorID *uint64,limit *int,userID uint64, convID uint64) ([]response.MessageRespons, error) {
	exst:=m.convRepo.GetExistByUserID(c,convID,userID)
	if !exst {
		return nil,errors.New("Unauthorization: Anda bukan bagian dari conversation tersebut")
	}
	if *cursorID<=0 {
		cursorID=nil
	}
	if *limit<=0 {
		*limit=20;
	}
	return m.megRepo.GetMessage(c,cursorID,*limit,convID) //karna limit sudah pasti punya nilai
}

// CreateMessageTx implements [MessageService].
func (m *messageServiceImpl) CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error {
	body = strings.TrimSpace(body) //hapus spasi di awal atau di akhir, jadi clear
	if body == "" {
		return errors.New("Body tidak boleh kosong")
	}
	return m.megRepo.CreateMessageTx(c, convID, senderID, body)
}
