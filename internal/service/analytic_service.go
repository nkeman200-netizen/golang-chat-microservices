package service

import (
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"context"
	"time"
)

type AnalyticService interface {
	DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error)
	TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error)
	UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error)
}

type analyticServiceImpl struct {
	anltRepo repository.AnalyticRepository
}

func NewAnalyticServiceImpl(anltRepo repository.AnalyticRepository) AnalyticService {
	return &analyticServiceImpl{anltRepo: anltRepo}
}

// DailyMessagesVolume implements [AnalyticService].
func (a *analyticServiceImpl) DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error) {
	if dateStart.IsZero() { //start tgl 4
		dateStart=time.Now()
	}
	if dateEnd.IsZero() { //end tgl 10
		dateEnd=dateStart.AddDate(0,0,1)
	}
	if dateEnd.Before(dateStart) { //date star & end sudah pasti isi
		dateEnd=dateStart.AddDate(0,0,1)
	}

	valoume,err:=a.anltRepo.DailyMessagesVolume(c,dateStart,dateEnd)
	if err != nil {
		return 0,errs.NewErrInternalServerErr(err)
	}
	return valoume,nil
}

// TopActiveConversations implements [AnalyticService].
func (a *analyticServiceImpl) TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error) {
	analConvs,err:=a.anltRepo.TopActiveConversations(c)
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return analConvs,nil
}

// UserGrowthAndAdoption implements [AnalyticService].
func (a *analyticServiceImpl) UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error) {
	analConv,err:=a.anltRepo.UserGrowthAndAdoption(c)
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return analConv,nil
}
