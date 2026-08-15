package database

import (
	"context"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"
)

func ConnectRedis() *redis.Client{
	clientR:=redis.NewClient(&redis.Options{Addr: "localhost:6379",Password: "",DB: 0})
	err:=clientR.Ping(context.Background()).Err()
	if err != nil {
		slog.Error("Gagal terhubung ke Redis", "error", err)
		os.Exit(1)
	}
	slog.Info("Koneksi ke memori Redis berhasil")
	return clientR
}