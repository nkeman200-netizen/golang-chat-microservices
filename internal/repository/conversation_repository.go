package repository

import (
	"chat-core/pkg/response"
	"context"
	"database/sql"
)

type ConversationRepository interface {
	CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (uint64, error)
	GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error)
	GetExistByUserID(c context.Context, convID uint64,userID uint64) bool
}

type conversationRepositoryImpl struct {
	db *sql.DB
}

func NewCreateConversationImpl(db *sql.DB) ConversationRepository {
	return &conversationRepositoryImpl{db: db}
}

// GetConversations implements [ConversationRepository].
func (cr *conversationRepositoryImpl) GetConversations(c context.Context,userID uint64) ([]response.ConversationRespons, error) {
	sql:=`select
		c.id,
		c.type,
		coalesce(c.name, u.name) as display_name,
		coalesce(c.avatar_url, u.avatar_url) as display_avatar,
		m.sender_id,
		m.body,
		c.last_message_at
		from conversations c
		join participants p_me on p_me.conversation_id=c.id 
			and p_me.user_id = ?
		left join participants p_oth on p_oth.conversation_id=c.id
			and p_oth.user_id != ? and c.type="private"
		left join messages m on m.conversation_id=c.id and m.id=(
				select max(ms.id) from messages ms where ms.conversation_id=c.id
			) 
		left join users u on u.id=p_oth.user_id
		order by c.last_message_at desc`

		rows,err:=cr.db.QueryContext(c,sql,userID,userID)
		if err != nil {
			return nil, err
		}
		var convs []response.ConversationRespons
		for rows.Next(){
			var conv response.ConversationRespons
			err:=rows.Scan(
					&conv.ID,
					&conv.Type,
					&conv.DisplayName,
					&conv.DisplayAvatar,
					&conv.SenderID,
					&conv.LastMessageText,
					&conv.LastMessageAt,
				)
			if err != nil {
				return nil, err
			}
			convs = append(convs, conv)
		}
		return convs,err
}

// CreateConversationTx implements [ConversationRepository].
func (cr *conversationRepositoryImpl) CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (uint64, error) {
	tx, err := cr.db.BeginTx(c, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	qr := "insert into conversations(name, type) values (?,?)"
	rslt, err := tx.ExecContext(c, qr, name, tipe)
	if err != nil {
		return 0, err
	}
	// ambil id baru dari insert conversation
	idNew, err := rslt.LastInsertId()
	if err != nil {
		return 0, err
	}

	qr2 := "insert into participants(conversation_id, user_id) values (?,?)"
	for i := 0; i < len(ids); i++ {
		_, err := tx.ExecContext(c, qr2, uint64(idNew), ids[i])
		if err != nil {
			return 0, err
		}
	}

	// akhir dari db transaction
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return uint64(idNew), nil
}

func (cr *conversationRepositoryImpl) GetExistByUserID(c context.Context, convID uint64,userID uint64) bool{
	qr:="select id from participants where conversation_id=? and user_id=?"
	var id uint64
	err:=cr.db.QueryRowContext(c,qr,convID,userID).Scan(&id)
	if err!=nil {
		if err== sql.ErrNoRows {
			return false
		}
	}
	return true
}
