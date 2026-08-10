package jwt

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type UserClaim struct {
	UserID uint64 `json:"user_id"`
	Role string `json:"role"`
	jwt.RegisteredClaims 
}

func GenerateToken(userId uint64, role string) (string, error) {
	claims:=UserClaim{
		UserID: userId,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24*time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: "chat-core-app",
		},
	}
	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	key:=os.Getenv("SECRET_KEY")
	signedString,err:=token.SignedString([]byte(key))
	if err != nil {
		return "", err
	}
	return signedString,nil
}