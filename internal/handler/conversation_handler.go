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
	"time"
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
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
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
		"user_id":userID,
		"conversations":conv,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil semua conversations",data)
}

func(ch *conversationHandler) SearchConversations(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	keyword:=r.URL.Query().Get("keyword")
	cursorTimeStr:=r.URL.Query().Get("cursor_time")
	cursorIDStr:=r.URL.Query().Get("cursor_id")
	limitStr:=r.URL.Query().Get("limit")
	tipeStr:=r.URL.Query().Get("type")
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)

	//parse parse
	cursorID,_:=strconv.ParseUint(cursorIDStr,10,64)
	limitInt,_:=strconv.Atoi(limitStr)
	cursorTime,_:=time.Parse(time.RFC3339,cursorTimeStr)


	convs,err:=ch.convSrv.SearchConversations(r.Context(),userID,keyword,&cursorTime,&cursorID,limitInt,tipeStr)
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
		"conversations":convs,
	}
	response.Success(w,http.StatusOK,"Berhasil mencari conversations by keyword",data)
}