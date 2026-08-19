package main

import (
	"chat-core/internal/database"
	"chat-core/internal/handler"
	mdd "chat-core/internal/middleware"
	"chat-core/internal/repository"
	"chat-core/internal/service"
	"chat-core/internal/worker"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	loc,err:=time.LoadLocation("Asia/Jakarta")
	if err == nil {
		time.Local=loc
	}
	//load pembaca env
	err = godotenv.Load()
	if err != nil {
		fmt.Println("Warning: File .env tidak ditemukan")
	}
	//load koneksi database
	db:=database.ConnectDB()
	redisClient:=database.ConnectRedis()
	
	userR:=repository.NewUserRepositoryImpl(db)
	userS:=service.NewUserServiceImp(userR)
	userH:=handler.NewUserHandler(userS)
	
	convKafkaWriter:=database.ConnectKafkaProducer("chat_conversation_event")
	defer convKafkaWriter.Close()
	convR:=repository.NewCreateConversationImpl(db)
	convS:=service.NewConversationServiceImpl(convR)
	convH:=handler.NewConversationHandler(convS,redisClient,convKafkaWriter)
	
	msgKafkaWriter:=database.ConnectKafkaProducer("chat_message_event")
	defer msgKafkaWriter.Close()
	msgR:=repository.NewMessageImpl(db)
	msgS:=service.NewMessageServiceImp(msgR,convR)
	msgH:=handler.NewMessageHandler(msgS,redisClient,msgKafkaWriter)
	
	anlyR:=repository.NewAnalyticRepositoryImpl(db)
	anlyS:=service.NewAnalyticServiceImpl(anlyR)
	anlyH:=handler.NewAnalyticHandlerImpl(anlyS)
	
	kafkaWorker:=worker.NewMessageWorker(msgS,redisClient)
	go kafkaWorker.Run()
	
	convWorker:=worker.NewConversationWorker(redisClient,convS)
	go convWorker.Run()
	
	//load koneksi router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	// Konfigurasi dasar CORS untuk tahap development
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"}, // Di production, ganti dengan domain frontend yang asli
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300, 
	}))


	r.Post("/api/v1/register",userH.Register)
	r.Post("/api/v1/login",userH.Login)

	r.Group(func(r chi.Router) {
		r.Use(mdd.AuthMiddleware)
		r.Get("/api/v1/profile",func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type","application/json")
			userID:=r.Context().Value(mdd.UserIDKey).(uint64)

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]uint{"user_id":uint(userID)})
		})
		
		r.Get("/api/v1/search",userH.Search)

		r.Post("/api/v1/conversation",convH.CreateConversationTx)
		r.Get("/api/v1/conversation",convH.GetConversations)
		r.Get("/api/v1/conversation/search",convH.SearchConversations)
		
		r.Post("/api/v1/conversation/{conversation_id}/message",msgH.CreateMessageTx)
		r.Get("/api/v1/conversation/{conversation_id}/message",msgH.GetMessage)
		r.Get("/api/v1/conversation/{conversation_id}/message/search",msgH.SearchMessage)
		
		r.Group(func(r chi.Router) {
			r.Use(mdd.AuthMiddlewareAdmin)
			r.Get("/api/v1/analytic/daily_message_volume",anlyH.DailyMessagesVolume)
			r.Get("/api/v1/analytic/top_active_conversations",anlyH.TopActiveConversations)
			r.Get("/api/v1/analytic/user_growth_and_adoption",anlyH.UserGrowthAndAdoption)

			r.Post("/api/v1/register/admin",userH.RegisterAdmin)
			
		})
	})

	//buka jalur komunikasi
	fmt.Println("\nserver menyala")
	port:=os.Getenv("CR_SERVE")
	err=http.ListenAndServe(port,r)
	if err != nil {
		fmt.Println("Gagal menyalakan server: ",err)
	}
}