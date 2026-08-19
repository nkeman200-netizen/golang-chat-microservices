package database

import (
	"context"
	"log/slog"
	"os"

	"github.com/segmentio/kafka-go"
)

func ConnectKafkaProducer(topicName string) *kafka.Writer {
	w:=&kafka.Writer{
		Addr: kafka.TCP("localhost:9092"),
		Topic: topicName,
		Balancer: &kafka.LeastBytes{},
	}

	conn,err:=kafka.DialLeader(context.Background(),"tcp","localhost:9092",topicName,0)
	if err != nil {
		slog.Error("Gagal terhubung ke kafka broker","topic",topicName,"error",err)
		os.Exit(1) 
	}
	conn.Close()
	slog.Info("Berhasil terhubung ke kafka broker","topic",topicName)
	return w
}