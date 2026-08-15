package main

import (
	"chat-core/internal/database"
	"chat-core/internal/repository"
	"chat-core/internal/service"
	"chat-core/internal/websocket"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main(){
	logger:=slog.New(slog.NewJSONHandler(os.Stdout,nil))
	slog.SetDefault(logger)
	err:=godotenv.Load(".env")
	if err != nil {
		slog.Error("Warning: File .env tidak dapat diakses", "error", err) // Menangkap jejak error
		os.Exit(1)
	}

	r:=chi.NewRouter()
	r.Use(middleware.Logger)

	db:=database.ConnectDB()
	
	convR:=repository.NewCreateConversationImpl(db)
	convS:=service.NewConversationServiceImpl(convR)
	msgR:=repository.NewMessageImpl(db)
	msgS:=service.NewMessageServiceImp(msgR,convR)
	
	clientR:=database.ConnectRedis()
	hub:=websocket.NewHub(convS,clientR)
	go hub.Run()

	r.Get("/api/v1/ws",func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWS(convS,msgS,hub,w,r)
	})


	port:=os.Getenv("WS_SERVE")
	slog.Info("Server menyala","port",port)
	err=http.ListenAndServe(port,r)
	if err != nil {
		slog.Error("Gagal menyalakan server WebSocket", "error", err)
		os.Exit(1)
	}
}