package worker

import (
	"chat-core/internal/entity"
	"chat-core/internal/service"
	"chat-core/pkg/envenlop"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type conversationWorker struct {
	convKafkaWorker *kafka.Reader
	redisClient *redis.Client
	convSrv service.ConversationService
}

func NewConversationWorker(redisClient *redis.Client, convSrv service.ConversationService) *conversationWorker{
	convKafkaWorker:=kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic: "chat_conversation_event",
		GroupID: "chat_mysql_conv_projector",
		MinBytes: 10e3, //10 kb
		MaxBytes: 10e6,// 10 mb
	})
	
	return &conversationWorker{
		convKafkaWorker: convKafkaWorker,
		redisClient: redisClient,
		convSrv: convSrv,
	}
}

func (cw *conversationWorker) Run(){
	for{
		msg,err:=cw.convKafkaWorker.ReadMessage(context.Background())
		if err != nil {
			slog.Error("Conversation worker: Gagal mengambil pesan dari conversation worker","error",err)
			time.Sleep(2*time.Second)
			continue 
		}
		var event entity.ConversationCreatedEvent
		err=json.Unmarshal(msg.Value,&event)
		if err != nil {
			slog.Error("Conversation worker: Gagal unmarshal pada event conversation worker","error",err)
			continue 
		}
		func ()  {
			cDB,cancelDB:=context.WithTimeout(context.Background(),3*time.Second)
			defer cancelDB()
			cRedis,cancleRedis:=context.WithTimeout(context.Background(),2*time.Second)
			defer cancleRedis()

			NewConv,err:=cw.convSrv.CreateConversationTx(cDB,event.Name,event.Tipe,event.IDs)
			if err != nil {
				slog.Error("Conversation worker: Gagal membuat conversation baru","error",err)
				// kirim error ke redis
				envenlope:=envenlop.EnvelopePattern[envenlop.ErrEnvenlopData]{
					Type: "error_conversation",
					ConversationID: 0,
					Data: envenlop.ErrEnvenlopData{
						EventID:event.EventID,
						UserID:event.IDs[len(event.IDs)-1],
						Message:"Gagal menyimpan conversation ke database",
					},
				}
				envenlopeBytes,_:=json.Marshal(envenlope)
				cw.redisClient.Publish(cRedis,"conversation_channel",envenlopeBytes)
				return
			}
			
			// kirim success
			envenlope:=envenlop.EnvelopePattern[*entity.ConversationCreatedEvent]{
				Type: "new_conversation",
				ConversationID: NewConv.ID,
				Data: &event,
			}
			envenlopeBytes,_:=json.Marshal(envenlope)
			cw.redisClient.Publish(cRedis,"conversation_channel",envenlopeBytes)
		}()
	}
}