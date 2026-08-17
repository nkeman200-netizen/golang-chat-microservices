package database

import (
	"context"
	"log/slog"
	"os"

	"github.com/segmentio/kafka-go"
)

func ConnectKafkaProducer() *kafka.Writer {
	w:=&kafka.Writer{
		Addr: kafka.TCP("localhost:9092"),
		Topic: "chat_message_event",
		Balancer: &kafka.LeastBytes{},
	}

	conn,err:=kafka.DialLeader(context.Background(),"tcp","localhost:9092","chat_message_event",0)
	if err != nil {
		slog.Error("Gagal terhubung ke kafka broker","error",err)
		os.Exit(1) 
	}
	conn.Close()
	slog.Info("Berhasil terhubung ke kafka broker")
	return w
}