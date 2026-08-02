package main

import (
	"chat-core/internal/database"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	db:=database.ConnectDB()
	_=db
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/tes",func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","application/json")
		respons:=map[string]string{
			"status": "aktif",
			"message":"siap nge-request",
		}

		json.NewEncoder(w).Encode(respons)
	})

	fmt.Println("\nserver menyala di 8080")
	http.ListenAndServe(":8080",r)
}