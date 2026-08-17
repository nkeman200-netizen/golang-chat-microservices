package worker

import (
	"chat-core/internal/entity"
	"chat-core/internal/service"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type EnvelopePattern struct {
	Type           string `json:"type"`
	ConversationID uint64 `json:"conversation_id"`
	Data           any    `json:"data"` // Tipe 'any' membuatnya bisa diisi struct apa saja
}

type MessageWorker struct {
	msgSrv service.MessageService
	kafkaReader *kafka.Reader
	redisClient *redis.Client
}

func NewMessageWorker(msgSrv service.MessageService,redisClient *redis.Client) *MessageWorker{
	msgReader:=kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic: "chat_message_event",
		GroupID: "chat_mysql_projector",
		MinBytes: 10e3, //10 kb
		MaxBytes: 10e6,// 10 mb
	})
	return &MessageWorker{
		msgSrv: msgSrv,
		kafkaReader: msgReader,
		redisClient: redisClient,
	}	
}
//write/query
func (mw *MessageWorker) Run(){
	for{
		kafkaMsg,err:=mw.kafkaReader.ReadMessage(context.Background())
		if err != nil {
			slog.Error("Gagal mengambil pesan di fetch message","error",err)
			time.Sleep(2*time.Second)
			continue
		}
		slog.Info("Worker menangkap even","key",kafkaMsg.Key)
		var event entity.MessageCreatedEvent
		err=json.Unmarshal(kafkaMsg.Value, &event)
		if err != nil {
			slog.Error("Kafka worker: Format pesan rusak","error",err)
			continue
		}
		func ()  {
			cDB,cancleDB:=context.WithTimeout(context.Background(),3*time.Second)
			err=mw.msgSrv.CreateMessageTx(cDB,event.ConversationID,event.SenderID,event.Body)
			defer cancleDB()
			
			cRedis,cancleRedis:=context.WithTimeout(context.Background(),2*time.Second)
			defer cancleRedis()
			if err != nil {
				slog.Error("Kafka worker: gagal menyimpan ke database","event_id",event.EventID,"error",err)
				errEnvelop:=&EnvelopePattern{
					Type:"error",
					ConversationID:event.ConversationID,
					Data:map[string]any{"event_id":event.EventID,"message":"Gagal menyimpan pesan"},
				}
				errBytes,_:=json.Marshal(errEnvelop)
				mw.redisClient.Publish(cRedis,"chat_channel",errBytes)
				cancleRedis()
				return 
			}
			successEnventlop:=EnvelopePattern{
				Type:"success",
				ConversationID:event.ConversationID,
				Data:event,
			}
			pubBytes,_:=json.Marshal(successEnventlop)
			mw.redisClient.Publish(cRedis,"chat_channel",pubBytes)
			
			slog.Info("Kafka worker: berhasil menyimpan ke database","event_id",event.EventID)
			
		}()
	}
}