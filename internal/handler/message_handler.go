package handler

import (
	"chat-core/internal/entity"
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type createReq struct{
	Body string `json:"body"`
}

type messageHandler struct {
	msgSrv service.MessageService
	redisClient *redis.Client
	kafkaWriter *kafka.Writer
}

func NewMessageHandler(msgSrv service.MessageService, redisClient *redis.Client,kafkaWriter *kafka.Writer) *messageHandler{
	return &messageHandler{
			msgSrv: msgSrv,
			redisClient: redisClient,
			kafkaWriter: kafkaWriter,
		}
}

func (m *messageHandler) CreateMessageTx(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	idmKey:=r.Header.Get("X-idempotency-key")
	if strings.TrimSpace(idmKey)=="" {
		response.Error(w,http.StatusBadRequest,"Header X-idempotency-key wajib disertakan")
		return 
	}

	key:=fmt.Sprintf("idempotency:message:%v",idmKey)
	// cek udh ada di redis apa blm, kalo udh ada kick requestnya. set if not exist
	isSet,err:=m.redisClient.SetNX(r.Context(),key,"processing",24*time.Hour).Result()
	if err != nil {
		response.Error(w,http.StatusInternalServerError,"Gagal memvalidasi idempotency key")
		return 
	}
	if !isSet {
		response.Success(w,http.StatusOK,"Pesan sudah diproses sebelumnya (idempotent)",nil)
		return 
	}
	// 1. ambil req
	var body createReq
	err=json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		m.redisClient.Del(r.Context(),idmKey) // hapus gembok kalo requesnya gagal
		response.Error(w,http.StatusBadRequest,"Format json salah: "+err.Error())
		return 
	}
	// 2. parse parse
	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)
	SenderID:=r.Context().Value(middleware.UserIDKey).(uint64)

	event:=entity.MessageCreatedEvent{
		EventID: idmKey,
		ConversationID: uint64(convIDInt),
		SenderID: SenderID,
		Body: body.Body,
		Timestamp: time.Now(),
	}

	// 3.tidak lagi call service msg, tapi publish ke kafka
	eventByte,err:=json.Marshal(event)
	if err != nil {
		m.redisClient.Del(r.Context(),idmKey) // hapus gembok kalo requesnya gagal
		slog.Error("Gagal memproses marshal event","error",err)
		response.Error(w,http.StatusBadRequest,"Gagal memproses pesan: "+err.Error())
		return 
	}
	err=m.kafkaWriter.WriteMessages(r.Context(),kafka.Message{
		Key: []byte(convIDStr),
		Value: eventByte,
	})
	if err != nil {
		m.redisClient.Del(r.Context(),idmKey) // hapus gembok kalo requesnya gagal
		slog.Error("Gagal publish write message kafka","error",err)
		response.Error(w,http.StatusBadRequest,"Gagal mengirim pesan ke server: "+err.Error())
		return 
	}

	// 4. return
	data:=map[string]any{
		"conversation_id":convID,
		"sender_id":SenderID,
		"message":body,
	}
	response.Success(w,http.StatusAccepted,"Berhasil menerima pesan dan sedang diproses",data)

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