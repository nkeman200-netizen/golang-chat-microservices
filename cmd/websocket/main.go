package main

import (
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

	hub:=websocket.NewHub()
	go hub.Run()

	r.Get("/api/v1/ws",func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWS(hub,w,r)
	})


	port:=os.Getenv("WS_SERVE")
	err=http.ListenAndServe(port,r)
	if err != nil {
		log.Fatal("Gagal menyalakan server WebSocket")
	}
}