package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"context"
	"strings"
	"time"
)

type ConversationService interface {
	CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (*entity.Conversation, error)
	GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error)
	SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error)
	GetParticipantsByConversationID(c context.Context, convID uint64) ([]response.ParticipantsRepons, error)
	GetExistByUserID(c context.Context, convID uint64, userID uint64) bool
}

type conversationServiceImpl struct {
	convRepo repository.ConversationRepository
}

func NewConversationServiceImpl(convRepo repository.ConversationRepository) ConversationService {
	return &conversationServiceImpl{convRepo: convRepo}
}

// GetExistByUserID implements [ConversationService].
func (cs *conversationServiceImpl) GetExistByUserID(c context.Context, convID uint64, userID uint64) bool {
	return cs.convRepo.GetExistByUserID(c,convID,userID)
}

// GetParticipantsByConversationID implements [ConversationService].
func (cs *conversationServiceImpl) GetParticipantsByConversationID(c context.Context, convID uint64) ([]response.ParticipantsRepons, error) {
	prts, err := cs.convRepo.GetParticipantsByConversationID(c, convID)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return prts, nil
}

// SearchConversations implements [ConversationService].
func (cs *conversationServiceImpl) SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error) {
	keyword = strings.TrimSpace(keyword)
	if limit == 0 {
		limit = 20
	}
	if cursorTime.IsZero() {
		cursorTime = nil
	}
	if *cursorID == 0 {
		cursorID = nil
	}
	tipe = strings.TrimSpace(tipe)
	if tipe != "" && tipe != "group" && tipe != "private" {
		return nil, errs.NewErrInvalidRequest("Forrmat filter salah")
	}

	convs, err := cs.convRepo.SearchConversations(c, userID, keyword, cursorTime, cursorID, limit, tipe)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return *convs, nil
}

// GetConversations implements [ConversationService].
func (cs *conversationServiceImpl) GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error) {
	convs, err := cs.convRepo.GetConversations(c, userID)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return *convs, nil
}

// CreateConversationTx implements [ConversationService].
func (cs *conversationServiceImpl) CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (*entity.Conversation, error) {
	if tipe != "private" && tipe != "group" {
		return nil, errs.NewErrInvalidRequest("Format tipe salah")
	}

	if name != nil && *name == "" {
		name = nil
	}

	if tipe == "group" && name == nil {
		return nil, errs.NewErrInvalidRequest("Conversation bertipe group harus memiliki nama")
	}

	idNew, err := cs.convRepo.CreateConversationTx(c, name, tipe, ids)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	var newConversation entity.Conversation
	newConversation.ID = idNew
	newConversation.Name = name
	newConversation.Type = tipe

	return &newConversation, nil
}
