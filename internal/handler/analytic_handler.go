package handler

import (
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type DailyMessagesVolume struct{
	DateStart time.Time `json:"date_start"`
	DateEnd time.Time `json:"date_end"`
}

type AnalyticHandler struct {
	anlSrv service.AnalyticService
}

func NewAnalyticHandlerImpl(anlSrv service.AnalyticService) *AnalyticHandler{
	return &AnalyticHandler{anlSrv: anlSrv}
}

func(h *AnalyticHandler) DailyMessagesVolume(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var dlyReq DailyMessagesVolume
	err:=json.NewDecoder(r.Body).Decode(&dlyReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Invalid json format")
		return 
	}

	volume,err:=h.anlSrv.DailyMessagesVolume(r.Context(),dlyReq.DateStart,dlyReq.DateEnd)
	if err != nil {
		var appErr *errs.AppError //ambil structnya, bukan salinannya
		if errors.As(err,&appErr) { //kiirmkan value structnya, bukan pointernya
			response.Error(w,appErr.Code,appErr.Message)
			return 
		}

		response.Error(w,http.StatusInternalServerError,"Terjadi kesalah yang tidak terduga")
		return
	}

	data:=map[string]int{
		"volume":volume,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil daily messages volume analytic",data)

}

func(h *AnalyticHandler) TopActiveConversations(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	topActives,err:=h.anlSrv.TopActiveConversations(r.Context())
	if err != nil {
		var appErr *errs.AppError //ambil structnya, bukan salinannya
		if errors.As(err,&appErr) { //kiirmkan value structnya, bukan pointernya
			response.Error(w,appErr.Code,appErr.Message)
			return 
		}

		response.Error(w,http.StatusInternalServerError,"Terjadi kesalah yang tidak terduga")
		return
	}

	data:=map[string]any{
		"top_active_conversations":topActives,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data top active conversations",data)

}

func(h *AnalyticHandler) UserGrowthAndAdoption(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	userAnalytics,err:=h.anlSrv.UserGrowthAndAdoption(r.Context())
	if err != nil {
		var appErr *errs.AppError //ambil structnya, bukan salinannya
		if errors.As(err,&appErr) { //kiirmkan value structnya, bukan pointernya
			response.Error(w,appErr.Code,appErr.Message)
			return 
		}

		response.Error(w,http.StatusInternalServerError,"Terjadi kesalah yang tidak terduga")
		return
	}

	data:=map[string]any{
		"user_analytics":userAnalytics,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data user analytic",data)
}