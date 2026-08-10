package service

import (
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"context"
	"strings"
)

type MessageService interface {
	CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error
	GetMessage(c context.Context, cursorID *uint64, limit *int, userID uint64, convID uint64) ([]response.MessageRespons, error)
	SearchMessage(c context.Context, cursorID *uint64, limit *int,userID uint64, convID uint64, keyword string) ([]response.MessageRespons, error)
}

type messageServiceImpl struct {
	megRepo  repository.MessageRepository
	convRepo repository.ConversationRepository
}

func NewMessageServiceImp(megRepo repository.MessageRepository, convRepo repository.ConversationRepository) MessageService {
	return &messageServiceImpl{megRepo: megRepo, convRepo: convRepo}
}

// SearchMessage implements [MessageService].
func (m *messageServiceImpl) SearchMessage(c context.Context, cursorID *uint64, limit *int,userID uint64, convID uint64, keyword string) ([]response.MessageRespons, error) {
	exst := m.convRepo.GetExistByUserID(c, convID, userID)
	if !exst {
		return nil, errs.NewErrUnauthorize("Unauthorization: Anda bukan bagian dari conversation tersebut")
	}
	if *cursorID <= 0 {
		cursorID = nil
	}
	if *limit <= 0 {
		*limit = 20
	}
	keyword=strings.TrimSpace(keyword)
	msgs,err:=m.megRepo.SearchMessage(c, cursorID, *limit,convID,keyword) //karna limit sudah pasti punya nilai
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return *msgs, nil
}

// GetMessage implements [MessageService].
func (m *messageServiceImpl) GetMessage(c context.Context, cursorID *uint64, limit *int, userID uint64, convID uint64) ([]response.MessageRespons, error) {
	exst := m.convRepo.GetExistByUserID(c, convID, userID)
	if !exst {
		return nil, errs.NewErrUnauthorize("Unauthorization: Anda bukan bagian dari conversation tersebut")
	}
	if *cursorID <= 0 {
		cursorID = nil
	}
	if *limit <= 0 {
		*limit = 20
	}
	
	msgs,err:=m.megRepo.GetMessage(c, cursorID, *limit, convID) //karna limit sudah pasti punya nilai
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return *msgs,nil
}

// CreateMessageTx implements [MessageService].
func (m *messageServiceImpl) CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error {
	body = strings.TrimSpace(body) //hapus spasi di awal atau di akhir, jadi clear
	if body == "" {
		return errs.NewErrInvalidRequest("Body tidak boleh kosong")
	}

	err:=m.megRepo.CreateMessageTx(c, convID, senderID, body)
	if err != nil {
		return errs.NewErrInternalServerErr(err)
	}
	return nil
}
