package handler

import (
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/response"
	"encoding/json"
	"net/http"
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