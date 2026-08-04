package handler

import (
	"chat-core/internal/service"
	"chat-core/pkg/response"
	"encoding/json"
	"net/http"
)

type RegisterRequest struct{
	Name string `json:"name"`
	Email string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

type userHandler struct {
	usrSrv service.UserService
}

func NewUserHandler(usrSrv service.UserService) *userHandler {
	return &userHandler{usrSrv: usrSrv}
}

func(h *userHandler) Register(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-type", "application/json")
	var regReq RegisterRequest

	err:=json.NewDecoder(r.Body).Decode(&regReq)
	if err!=nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")	
		return 
	}
	usr,err:=h.usrSrv.RegisterUser(r.Context(),regReq.Name,regReq.Email,regReq.Password)
	if err!=nil {
		response.Error(w,http.StatusInternalServerError,err.Error())	
		return 
	}

	response.Success(w,http.StatusCreated,"Register pengguna berhasil",usr)
}

func(h *userHandler) Login(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var logReq LoginRequest
	err:=json.NewDecoder(r.Body).Decode(&logReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")
		return 
	}
	jwt,err:=h.usrSrv.LoginUser(r.Context(),logReq.Email,logReq.Password)
	if err != nil {
		response.Error(w,http.StatusInternalServerError,err.Error())
		return 
	}
	data:=map[string]string{
		"token":jwt,
	}
	response.Success(w,http.StatusOK,"Berhasil login",data)

}