package main

import (
	"chat-core/internal/database"
	"chat-core/internal/handler"
	"chat-core/internal/repository"
	"chat-core/internal/service"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	//load pembaca env
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Warning: File .env tidak ditemukan, menggunakan variabel sistem")
	}
	//load koneksi database
	db:=database.ConnectDB()

	userR:=repository.NewUserRepositoryImpl(db)
	userS:=service.NewUserServiceImp(userR)
	userH:=handler.NewUserHandler(userS)

	//load koneksi router
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Post("/api/v1/register",userH.Register)
	r.Post("/api/v1/login",userH.Login)

	//buka jalur komunikasi
	fmt.Println("\nserver menyala di 8080")
	err=http.ListenAndServe(":8080",r)
	if err != nil {
		fmt.Println("Gagal menyalakan server: ",err)
	}
}