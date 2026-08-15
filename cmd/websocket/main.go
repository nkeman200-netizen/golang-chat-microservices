package main

import (
	"chat-core/internal/database"
	"chat-core/internal/repository"
	"chat-core/internal/service"
	"chat-core/internal/websocket"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main(){
	err:=godotenv.Load(".env")
	if err != nil {
		log.Fatal("Warning: File .env tidak dapat diakses") //gabisa hidup tanpa env
	}

	r:=chi.NewRouter()
	r.Use(middleware.Logger)

	db:=database.ConnectDB()
	
	convR:=repository.NewCreateConversationImpl(db)
	convS:=service.NewConversationServiceImpl(convR)
	msgR:=repository.NewMessageImpl(db)
	msgS:=service.NewMessageServiceImp(msgR,convR)
	
	hub:=websocket.NewHub(convS)
	go hub.Run()

	r.Get("/api/v1/ws",func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWS(msgS,hub,w,r)
	})


	port:=os.Getenv("WS_SERVE")
	log.Println("Server menyala di port:"+port)
	err=http.ListenAndServe(port,r)
	if err != nil {
		log.Fatal("Gagal menyalakan server WebSocket")
	}
}