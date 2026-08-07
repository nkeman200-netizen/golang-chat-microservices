package handler

import (
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/response"
	"encoding/json"
	"net/http"
)

type CreateRequest struct {
	Tipe string `json:"type"`
	Name *string `json:"name"` //kalo bikn group, userid nya kan ga pasti cuma dua, gimana ya? aku ingetnya pake ...args
	IDs []uint64 `json:"ids"`
}
	
type conversationHandler struct {
	convSrv service.ConversationService
}

func NewConversationHandler(convSrv service.ConversationService) *conversationHandler {
	return &conversationHandler{convSrv: convSrv}
}

func (ch *conversationHandler) CreateConversationTx(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// ambil request
	var createReq CreateRequest
	err:=json.NewDecoder(r.Body).Decode(&createReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")
		return 
	}

	//user yang request wajib join
	currentUser:=r.Context().Value(middleware.UserIDKey).(uint64)
	createReq.IDs = append(createReq.IDs, currentUser)
	//panggil service, ambil entity conversation baru
	newConv,err:=ch.convSrv.CreateConversationTx(
			r.Context(),
			createReq.Name,
			createReq.Tipe,
			createReq.IDs,
		)
	if err != nil {
		response.Error(w,http.StatusInternalServerError,"Eror pada server: "+err.Error())
		return 
	}
	//maping data json
	data:=map[string]any{
		"conversation":newConv,
		"participants_id":createReq.IDs,
	}

	// respons created, return data new conversation dan id participants
	response.Success(w,http.StatusCreated,"Berhail membuat conversation baru",data)
}

func(ch *conversationHandler) GetConversations(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)
	conv,err:=ch.convSrv.GetConversations(r.Context(),userID)
	if err != nil {
		response.Error(w,http.StatusInternalServerError,"kesalahan pada server: "+err.Error())
		return 
	}
	data:=map[string]any{
		"user_id":userID,
		"conversations":conv,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil semua conversations",data)
}