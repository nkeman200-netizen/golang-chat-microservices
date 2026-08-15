package repository

import (
	"chat-core/internal/entity"
	"context"
	"database/sql"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User,error)
}

type userRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(db *sql.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

// CreateUser implements [UserRepository].
func (u *userRepositoryImpl) CreateUser(ctx context.Context, user *entity.User) error {
	qry := "insert into users(name,email,password,avatar_url,role) values (?,?,?,?,?)"
	rslt, err := u.db.ExecContext(ctx, qry, user.Name, user.Email, user.Password, user.AvatarURL,user.Role)
	if err != nil {
		return err
	}
	id, err := rslt.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint64(id)
	return nil
}

// FindByEmail implements [UserRepository].
func (u *userRepositoryImpl) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var usr entity.User
	qr := "select id, name, email, password, deleted_at,role from users where email=?"
	err := u.db.QueryRowContext(ctx, qr, email).Scan( //kalo result 0, langsung lempar eror
		&usr.ID,
		&usr.Name,
		&usr.Email,
		&usr.Password,
		&usr.DeletedAt,
		&usr.Role,
	)
	if err != nil { //eror terbagi jadi dua case
		if err == sql.ErrNoRows { //1. kalo emailnya ga dipake
			return nil, nil
		}
		return nil, err //2. dan kalo querynya salah
	}
	return &usr, nil //kalo querynya bener
}

// SearchUsers implements [UserRepository].
func (u *userRepositoryImpl) SearchUsers(c context.Context, name string,  cursorID uint64, limit int) (*[]entity.User,error) {
	qr:="select id,name, email, avatar_url from users where id > ? and (name like ? or email like ?)order by id asc limit ?"
	rows,err:=u.db.QueryContext(c,qr,cursorID,"%"+name+"%","%"+name+"%",limit)
	if err != nil { //kalo query context tidak return eror kalo gada data yang ditemukan
		return nil, err
	}
	defer rows.Close()
	var users []entity.User=make([]entity.User, 0,limit)

	for rows.Next(){
		var user entity.User
		
		err:=rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.AvatarURL,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return &users,nil
}