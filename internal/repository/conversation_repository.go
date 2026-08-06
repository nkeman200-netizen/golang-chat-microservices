package repository

import (
	"context"
	"database/sql"
)

type ConversationRepository interface {
	CreateConversationTx(c context.Context, name *string, tipe string,ids []uint64) (uint64,error)
}

type conversationRepositoryImpl struct {
	db *sql.DB
}

func NewCreateConversationImpl(db *sql.DB) ConversationRepository {
	return &conversationRepositoryImpl{db: db}
}

// CreateConversationTx implements [ConversationRepository].
func (cr *conversationRepositoryImpl) CreateConversationTx(c context.Context, name *string, tipe string,ids []uint64) (uint64,error) {
	tx,err:=cr.db.BeginTx(c,&sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0,err
	}
	defer tx.Rollback()
	qr:="insert into conversations(name, type) values (?,?)"
	rslt,err:=tx.ExecContext(c,qr,name,tipe)
	if err != nil {
		return 0,err
	}
	// ambil id baru dari insert conversation
	idNew,err:=rslt.LastInsertId()
	if err != nil {
		return 0,err
	}

	qr2:="insert into participants(conversation_id, user_id) values (?,?)"
	for i := 0; i < len(ids); i++ {
		_,err:=tx.ExecContext(c,qr2,uint64(idNew),ids[i])
		if err != nil {
			return 0,err
		}
	}

	// akhir dari db transaction
	if err:=tx.Commit(); err!=nil {
		return 0,err
	}
	return uint64(idNew),nil
}
