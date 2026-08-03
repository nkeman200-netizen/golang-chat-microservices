package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User,error)
}

type userServiceImp struct {
	repo repository.UserRepository
}

func NewUserServiceImp(repo repository.UserRepository) UserService {
	return &userServiceImp{repo: repo}
}

// RegisterUser implements [UserService].
func (u *userServiceImp) RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User,error) {
	existUser,err:=u.repo.FindByEmail(c,email)
	if err!=nil{ //kalo ada eror
		return nil,errors.New("Gagal memeriksa database: "+err.Error())
	}
	if existUser!=nil { // kalo hasilnya ketemu, artinya ada duplikasi
		return nil, errors.New("Email telah terdaftar. Silahkan login atau gunakan email lain")
	}
	hash,err:=bcrypt.GenerateFromPassword([]byte(rawPassword),bcrypt.DefaultCost)
	if err!=nil {
		return nil,errors.New("Gagal generate password: "+err.Error())
	}

	var usr entity.User
	usr.Name=name
	usr.Email=email
	usr.Password=string(hash)
	err=u.repo.CreateUser(c,&usr)
	if err!=nil {
		return nil,errors.New("Repository error: "+err.Error())
	}
	return &usr,nil
}
