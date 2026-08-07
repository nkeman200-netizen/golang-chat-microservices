package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"chat-core/pkg/response"
	"context"
	"errors"
)

type ConversationService interface {
	CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (*entity.Conversation, error)
	GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error)
}

type conversationServiceImpl struct {
	convRepo repository.ConversationRepository
}

func NewConversationServiceImpl(convRepo repository.ConversationRepository) ConversationService {
	return &conversationServiceImpl{convRepo: convRepo}
}

// GetConversations implements [ConversationService].
func (cs *conversationServiceImpl) GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error) {
	return cs.convRepo.GetConversations(c,userID)
}

// CreateConversationTx implements [ConversationService].
func (cs *conversationServiceImpl) CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (*entity.Conversation, error) {
	if tipe != "private" && tipe != "group" {
		return nil, errors.New("Format tipe salah")
	}

	if name != nil && *name == "" {
		name = nil
	}

	if tipe == "group" && name == nil {
		return nil, errors.New("Conversation bertipe group harus memiliki nama")
	}

	idNew, err := cs.convRepo.CreateConversationTx(c, name, tipe, ids)
	if err != nil {
		return nil, err
	}
	var newConversation entity.Conversation
	newConversation.ID = idNew
	newConversation.Name = name
	newConversation.Type = tipe

	return &newConversation, nil
}
