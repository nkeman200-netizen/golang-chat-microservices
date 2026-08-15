package repository

import (
	"chat-core/pkg/response"
	"context"
	"database/sql"
	"time"
)

type AnalyticRepository interface {
	DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error)
	TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error)
	UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error)
}

type analyticRepositoryImpl struct {
	db *sql.DB
}

func NewAnalyticRepositoryImpl(db *sql.DB) AnalyticRepository {
	return &analyticRepositoryImpl{db: db}
}

// DailyMessagesVolume implements [AnalyticRepository].
func (a *analyticRepositoryImpl) DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error) {
	qr:="select count(*) from messages where created_at >= ? and created_at <= ?"
	rows:=a.db.QueryRowContext(c,qr,dateStart,dateEnd)

	var count int
	err:=rows.Scan(&count)
	if err!=nil {
		return 0,err
	}
	return count,nil
}

// TopActiveConversations implements [AnalyticRepository].
func (a *analyticRepositoryImpl) TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error) {
	qr:=`SELECT 
			c.id, 
			COALESCE(c.name, 'Private Chat') AS conversation_name, 
			COUNT(m.id) AS message_count
		FROM conversations c
		JOIN messages m ON c.id = m.conversation_id
		GROUP BY c.id
		ORDER BY message_count DESC
		LIMIT 5`

	rows,err:=a.db.QueryContext(c,qr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var convs []response.AnalyticConversationRespons
	for rows.Next(){
		var conv response.AnalyticConversationRespons
		err:=rows.Scan(
			&conv.ID,
			&conv.DisplayName,
			&conv.CountMessage,
		)
		if err != nil {
			return nil, err
		}

		convs=append(convs, conv)
	}

	return &convs,nil
}

// UserGrowthAndAdoption implements [AnalyticRepository].
func (a *analyticRepositoryImpl) UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error) {
	var rsp response.UserGrowthAndAdoptionRespons
	
	qr:="SELECT COUNT(*) AS total_users FROM users"
	err:=a.db.QueryRowContext(c,qr).Scan(&rsp.TotalUsers)
	if err!=nil{
		return nil,err
	}
	
	qr2:="SELECT COUNT(DISTINCT sender_id) AS active_users FROM messages"
	err=a.db.QueryRowContext(c,qr2).Scan(&rsp.ActiveUsers)

	if err!=nil{
		return nil,err
	}

	return &rsp,nil
}
