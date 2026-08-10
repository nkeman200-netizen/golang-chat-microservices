package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/jwt"
	"context"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User, error)
	LoginUser(c context.Context, email string, password string) (string, error)
	SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User, error)
	RegisterAdmin(c context.Context, name string, email string, rawPassword string) (*entity.User, error)
}

type userServiceImp struct {
	repo repository.UserRepository
}

func NewUserServiceImp(repo repository.UserRepository) UserService {
	return &userServiceImp{repo: repo}
}

// RegisterUser implements [UserService].
func (u *userServiceImp) RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User, error) {
	existUser, err := u.repo.FindByEmail(c, email)
	if err != nil { //kalo ada eror
		return nil, errs.NewErrInternalServerErr(err)
	}
	if existUser != nil { // kalo hasilnya ketemu, artinya ada duplikasi
		// return nil, errors.New("Email telah terdaftar. Silahkan login atau gunakan email lain")
		return nil, errs.NewErrInvalidRequest("Email telah terdaftar. Silahkan login atau gunakan email lain")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}

	var usr entity.User
	usr.Name = name
	usr.Email = email
	usr.Role="user"
	usr.Password = string(hash)
	err = u.repo.CreateUser(c, &usr)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return &usr, nil
}

// RegisterUser implements [UserService].
func (u *userServiceImp) RegisterAdmin(c context.Context, name string, email string, rawPassword string) (*entity.User, error) {
	existUser, err := u.repo.FindByEmail(c, email)
	if err != nil { //kalo ada eror
		return nil, errs.NewErrInternalServerErr(err)
	}
	if existUser != nil { // kalo hasilnya ketemu, artinya ada duplikasi
		// return nil, errors.New("Email telah terdaftar. Silahkan login atau gunakan email lain")
		return nil, errs.NewErrInvalidRequest("Email telah terdaftar. Silahkan login atau gunakan email lain")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}

	var usr entity.User
	usr.Name = name
	usr.Email = email
	usr.Role="admin"
	usr.Password = string(hash)
	err = u.repo.CreateUser(c, &usr)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return &usr, nil
}

func (u *userServiceImp) LoginUser(c context.Context, email string, password string) (string, error) {
	user, err := u.repo.FindByEmail(c, email)
	if err != nil {
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}
	if user == nil { // kalo hasilnya ketemu, artinya ada duplikasi
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}
	//compare/bandingkan password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}

	signedString, err := jwt.GenerateToken(user.ID,user.Role)
	if err != nil {
		return "", errs.NewErrInternalServerErr(err)
	}
	return signedString, nil
}

// SearchUsers implements [UserService].
func (u *userServiceImp) SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User, error) {
	if limit<=0 {
		limit=10
	}
	if limit>100 {
		limit=100
	}
	name= strings.TrimSpace(name)
	//cursorid ga perlu di pointer, karena query kita id > ?
	users,err:=u.repo.SearchUsers(c,name,cursorID,limit) 
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return users,nil
}