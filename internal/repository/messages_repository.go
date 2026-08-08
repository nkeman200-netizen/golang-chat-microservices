package repository

import (
	"context"
	"database/sql"
)

type MessageRepository interface {
	CreateMessageTx(c context.Context,convID uint64, senderID uint64, body string) error
}

type messageRepositoryImpl struct {
	db *sql.DB
}

func NewMessageImpl(db *sql.DB) MessageRepository {
	return &messageRepositoryImpl{db: db}
}

// CreateMessageTx implements [MessageRepository].
func (m *messageRepositoryImpl) CreateMessageTx(c context.Context,convID uint64, senderID uint64, body string) error {
	tx,err:=m.db.BeginTx(c,&sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qr:="insert into messages(conversation_id, sender_id, body) values (?,?,?)"
	_,err=tx.ExecContext(c,qr,convID,senderID,body)
	if err != nil {
		return err
	}
	qr2:="update conversations set last_message_at=CURRENT_TIMESTAMP where id=?"
	_,err=tx.ExecContext(c,qr2,convID)
	if err != nil {
		return err
	}

	err=tx.Commit()
	if err != nil {
		return err
	}	
	return nil
}
