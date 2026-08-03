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

type APIRespons struct{
	Status string `json:"status"`
	Message string `json:"message"`
	Data interface{} `json:"data,omitempty"`
}

type userHandler struct {
	usrSrv service.UserService
}

func NewUserHanler(usrSrv service.UserService) *userHandler {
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