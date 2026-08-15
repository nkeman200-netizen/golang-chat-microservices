package repository

import (
	"chat-core/pkg/response"
	"context"
	"database/sql"
)

type MessageRepository interface {
	CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error
	GetMessage(c context.Context, cursorID *uint64, limit int, convID uint64) (*[]response.MessageRespons, error)
	SearchMessage(c context.Context, cursorID *uint64, limit int, convID uint64, keyword string) (*[]response.MessageRespons, error)
}

type messageRepositoryImpl struct {
	db *sql.DB
}

func NewMessageImpl(db *sql.DB) MessageRepository {
	return &messageRepositoryImpl{db: db}
}

// SearchMessage implements [MessageRepository].
func (m *messageRepositoryImpl) SearchMessage(c context.Context, cursorID *uint64, limit int, convID uint64, keyword string) (*[]response.MessageRespons, error) {
	var arg []any
	var qr string

	if cursorID == nil {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=? and body like ?
				order by id desc
				limit ?
		`
		arg = append(arg, convID,"%"+keyword+"%", limit)
	} else {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=? and id < ? and body like ?
				order by id desc
				limit ?
			`
		arg = append(arg, convID,"%"+keyword+"%", *cursorID, limit)
	}

	rows, err := m.db.QueryContext(c, qr, arg...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var messages []response.MessageRespons
	for rows.Next() {
		var message response.MessageRespons
		err := rows.Scan(
			&message.ID,
			&message.SenderID,
			&message.Body,
			&message.CreatedAt,
			&message.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return &messages, nil
}

// GetMessage implements [MessageRepository].
func (m *messageRepositoryImpl) GetMessage(c context.Context, cursorID *uint64, limit int, convID uint64) (*[]response.MessageRespons, error) {
	var arg []any
	var qr string
	if cursorID == nil {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=?
				order by id desc
				limit ?
		`
		arg = append(arg, convID, limit)
	} else {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=? and id < ?
				order by id desc
				limit ?
			`
		arg = append(arg, convID, *cursorID, limit)
	}

	rows, err := m.db.QueryContext(c, qr, arg...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var messages []response.MessageRespons
	for rows.Next() {
		var message response.MessageRespons
		err := rows.Scan(
			&message.ID,
			&message.SenderID,
			&message.Body,
			&message.CreatedAt,
			&message.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return &messages, nil
}

// CreateMessageTx implements [MessageRepository].
func (m *messageRepositoryImpl) CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error {
	tx, err := m.db.BeginTx(c, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qr := "insert into messages(conversation_id, sender_id, body) values (?,?,?)"
	_, err = tx.ExecContext(c, qr, convID, senderID, body)
	if err != nil {
		return err
	}
	qr2 := "update conversations set last_message_at=CURRENT_TIMESTAMP where id=?"
	_, err = tx.ExecContext(c, qr2, convID)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}
	return nil
}
