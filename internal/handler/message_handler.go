package handler

import (
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/response"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type createReq struct{
	ConvID uint64 `json:"conversation_id"`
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

	var createReq createReq
	err:=json.NewDecoder(r.Body).Decode(&createReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json salah: "+err.Error())
		return 
	}

	SenderID:=r.Context().Value(middleware.UserIDKey).(uint64)
	err=m.msgSrv.CreateMessageTx(r.Context(),createReq.ConvID,SenderID,createReq.Body)
	if err != nil {
		response.Error(w,http.StatusInternalServerError,"Masalah pada server: "+err.Error())
		return 
	}

	data:=map[string]any{
		"conversation_id":createReq.ConvID,
		"sender_id":SenderID,
		"body":createReq.Body,
	}
	response.Success(w,http.StatusCreated,"Berhasil membuat pesan baru",data)

}

func (m *messageHandler) GetMessage(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	convIDStr:=chi.URLParam(r,"id")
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
		response.Error(w,http.StatusInternalServerError,"masalah pada server: "+err.Error())
		return 
	}

	data:=map[string]any{
		"user_id": userID,
		"conversation_id":convID,
		"messages": msgs,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data pesan",data)
}