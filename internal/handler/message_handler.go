package handler

import (
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type createReq struct{
	Body string `json:"body"`
}

type messageHandler struct {
	msgSrv service.MessageService
}

func NewMessageHandler(msgSrv service.MessageService) *messageHandler{
	return &messageHandler{msgSrv: msgSrv}
}

func (m *messageHandler) CreateMessageTx(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	// 1. ambil req
	var body createReq
	err:=json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json salah: "+err.Error())
		return 
	}
	// 2. parse parse
	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)
	SenderID:=r.Context().Value(middleware.UserIDKey).(uint64)

	// 3. hit service
	err=m.msgSrv.CreateMessageTx(r.Context(),convID,SenderID,body.Body)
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

	// 4. return
	data:=map[string]any{
		"conversation_id":convID,
		"sender_id":SenderID,
		"message":body,
	}
	response.Success(w,http.StatusCreated,"Berhasil membuat pesan baru",data)

}

func (m *messageHandler) GetMessage(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)

	limit:=r.URL.Query().Get("limit")
	cursorID:=r.URL.Query().Get("cursor_id")

	limitInt,_:=strconv.Atoi(limit)
	cursorIDInt,_:=strconv.Atoi(cursorID)
	cursorIDUint:=uint64(cursorIDInt)
	
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)
	
	msgs,err:=m.msgSrv.GetMessage(r.Context(),&cursorIDUint,&limitInt,userID,convID)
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

	data:=map[string]any{
		"user_id": userID,
		"conversation_id":convID,
		"messages": msgs,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data pesan",data)
}

func (m *messageHandler) SearchMessage(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)

	limit:=r.URL.Query().Get("limit")
	cursorID:=r.URL.Query().Get("cursor_id")
	keyword:=r.URL.Query().Get("keyword")

	limitInt,_:=strconv.Atoi(limit)
	cursorIDInt,_:=strconv.Atoi(cursorID)
	cursorIDUint:=uint64(cursorIDInt)
	
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)
	
	msgs,err:=m.msgSrv.SearchMessage(r.Context(),&cursorIDUint,&limitInt,userID,convID,keyword)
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

	data:=map[string]any{
		"user_id": userID,
		"conversation_id":convID,
		"messages": msgs,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data pesan",data)
}