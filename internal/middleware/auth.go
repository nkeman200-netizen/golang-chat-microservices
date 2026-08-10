package middleware

import (
	jwtL "chat-core/pkg/jwt"
	"chat-core/pkg/response"
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ContexKey string
const UserIDKey ContexKey= "user_id"

func AuthMiddleware(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth:=r.Header.Get("Authorization")
		if auth =="" {
			response.Error(w,http.StatusUnauthorized,"Token tidak ditemukan")
			return 
		}
		
		authSlice:=strings.Split(auth, " ")
		if len(authSlice)!=2 || authSlice[0]!="Bearer" {
			response.Error(w,http.StatusUnauthorized,"Token kosong atau tidak valid: harus berawalan 'Bearer'")
			return 
		}

		tokenString:=authSlice[1]
		claims:=&jwtL.UserClaim{}
		token,err:=jwt.ParseWithClaims(tokenString,claims,func(t *jwt.Token) (any, error) {
			if _,ok:=t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil,http.ErrAbortHandler
			}
			return []byte(os.Getenv("SECRET_KEY")),nil
		})
		
		if err!=nil || !token.Valid{
			response.Error(w,http.StatusUnauthorized,"Token tidak valid atau kadaluarsa")
			return 
		}

		ctx:=context.WithValue(r.Context(),UserIDKey,claims.UserID)
		next.ServeHTTP(w,r.WithContext(ctx))
	})
}

func AuthMiddlewareAdmin(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth:=r.Header.Get("Authorization")
		if auth =="" {
			response.Error(w,http.StatusUnauthorized,"Token tidak ditemukan")
			return 
		}
		
		authSlice:=strings.Split(auth, " ")
		if len(authSlice)!=2 || authSlice[0]!="Bearer" {
			response.Error(w,http.StatusUnauthorized,"Token kosong atau tidak valid: harus berawalan 'Bearer'")
			return 
		}

		tokenString:=authSlice[1]
		claims:=&jwtL.UserClaim{}
		token,err:=jwt.ParseWithClaims(tokenString,claims,func(t *jwt.Token) (any, error) {
			if _,ok:=t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil,http.ErrAbortHandler
			}
			return []byte(os.Getenv("SECRET_KEY")),nil
		})

		if claims.Role!= "admin" {
			response.Error(w,http.StatusUnauthorized,"Akses ditolak")
			return 
		}
		if err!=nil || !token.Valid{
			response.Error(w,http.StatusUnauthorized,"Token tidak valid atau kadaluarsa")
			return 
		}

		ctx:=context.WithValue(r.Context(),UserIDKey,claims.UserID)
		next.ServeHTTP(w,r.WithContext(ctx))
	})
}