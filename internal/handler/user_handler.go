package handler

import (
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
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

type PaginateRequest struct{
	CursorID uint64 `json:"cursor_id"`
	Limit int `json:"limit"`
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
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}

	response.Success(w,http.StatusCreated,"Register pengguna berhasil",usr)
}

func(h *userHandler) RegisterAdmin(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-type", "application/json")
	var regReq RegisterRequest

	err:=json.NewDecoder(r.Body).Decode(&regReq)
	if err!=nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")	
		return 
	}
	usr,err:=h.usrSrv.RegisterAdmin(r.Context(),regReq.Name,regReq.Email,regReq.Password)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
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

func(h *userHandler) Search(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	// yang diambil dari query sudah pasti bertipe string
	name:=r.URL.Query().Get("name")
	cursorID:=r.URL.Query().Get("cursor_id")
	limit:=r.URL.Query().Get("limit")

	// parse parse dulu
	cursorIDUint,_:=strconv.ParseUint(cursorID,10,64)
	limitInt,_:=strconv.Atoi(limit)

	users,err:=h.usrSrv.SearchUsers(r.Context(),name,cursorIDUint,limitInt)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}
	response.Success(w,http.StatusOK,"Berhasil mencari users",users)
}