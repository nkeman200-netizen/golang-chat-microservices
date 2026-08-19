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

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type CreateRequest struct {
	Tipe string `json:"type"`
	Name *string `json:"name"` //kalo bikn group, userid nya kan ga pasti cuma dua, gimana ya? aku ingetnya pake ...args
	IDs []uint64 `json:"ids"`
}
	
type conversationHandler struct {
	convSrv service.ConversationService
	redisClient *redis.Client
	kafkaWriter *kafka.Writer
}

func NewConversationHandler(convSrv service.ConversationService,redisClient *redis.Client,kafkaWriter *kafka.Writer) *conversationHandler {
	return &conversationHandler{convSrv: convSrv,redisClient: redisClient,kafkaWriter: kafkaWriter}
}

func (ch *conversationHandler) CreateConversationTx(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Cek redis
	idmKey:=r.Header.Get("X-idempotency-key")
	if strings.TrimSpace(idmKey)=="" {
		response.Error(w,http.StatusBadRequest,"Header X-idempotency-key wajib disertakan")
		return 
	}
	key:=fmt.Sprintf("idempotency:conversation:%v",idmKey)
	isSet,err:=ch.redisClient.SetNX(r.Context(),key,"processing",24*time.Hour).Result()
	if err != nil {
		slog.Error("Redis chech idempotency key bermasalah","error",err)
		response.Error(w,http.StatusBadRequest,"Gagal mengidentifikasi idempotency key")
		return 
	}
	if !isSet {// apakah melakukan set baru atau tidak
		response.Success(w,http.StatusOK,"Request sudah diproses sebelumnya (idempotent)",nil)
		return 
	}

	// 2ambil request
	var createReq CreateRequest
	err=json.NewDecoder(r.Body).Decode(&createReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")
		return 
	}

	//user yang request wajib join
	currentUser:=r.Context().Value(middleware.UserIDKey).(uint64)
	createReq.IDs = append(createReq.IDs, currentUser)

	eventCreated:=entity.ConversationCreatedEvent{
		EventID: idmKey,
		Tipe: createReq.Tipe,
		Name: createReq.Name,
		IDs: createReq.IDs,
		Timestamp: time.Now(),
	}
	evenByte,err:=json.Marshal(eventCreated)
	if err != nil {
		slog.Error("Failed Marshal pada conversation create","error",err)
		response.Error(w,http.StatusBadRequest,"Gagal memproses pesan")
		return 
	}
	err=ch.kafkaWriter.WriteMessages(r.Context(),kafka.Message{
		Key: []byte(idmKey),
		Value: evenByte,
	})
	if err != nil {
		ch.redisClient.Del(r.Context(),key)
		slog.Error("Gagal publish write message kafka pada conversation create","error",err)
		response.Error(w,http.StatusInternalServerError,"Gagal mengirim pesan pada server")
		return
	}
	data:=map[string]any{
		"name":createReq.Name,
		"type":createReq.Tipe,
		"participants_id":createReq.IDs,
	}
	response.Success(w,http.StatusAccepted,"Create conversation berhasi diproses",data)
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