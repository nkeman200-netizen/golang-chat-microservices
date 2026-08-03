package repository

import (
	"chat-core/internal/entity"
	"context"
	"database/sql"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
}

type userRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(db *sql.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

// CreateUser implements [UserRepository].
func (u *userRepositoryImpl) CreateUser(ctx context.Context, user *entity.User) error {
	qry:="insert into users(name,email,password,avatar_url) values (?,?,?,?)"
	rslt,err:=u.db.ExecContext(ctx,qry,user.Name,user.Email,user.Password,user.AvatarURL)
	if err!=nil {
		return err
	}
	id,err:=rslt.LastInsertId()
	if err!=nil {
		return err
	}
	user.ID=uint64(id)
	return nil
}

// FindByEmail implements [UserRepository].
func (u *userRepositoryImpl) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var usr entity.User
	qr:="select id, name, email, password, deleted_at from users where email=?"
	err:=u.db.QueryRowContext(ctx,qr,email).Scan(
		&usr.ID,
		&usr.Name,
		&usr.Email,
		&usr.Password,
		&usr.DeletedAt,
	)
	if err!=nil { //eror terbagi jadi dua case
		if err==sql.ErrNoRows { //1. kalo emailnya ga dipake
			return nil,nil
		}
		return nil,err //2. dan kalo querynya salah
	}
	return &usr,nil //kalo querynya bener
}

