This file is a merged representation of the entire codebase, combined into a single document by Repomix.

# File Summary

## Purpose
This file contains a packed representation of the entire repository's contents.
It is designed to be easily consumable by AI systems for analysis, code review,
or other automated processes.

## File Format
The content is organized as follows:
1. This summary section
2. Repository information
3. Directory structure
4. Repository files (if enabled)
5. Multiple file entries, each consisting of:
  a. A header with the file path (## File: path/to/file)
  b. The full contents of the file in a code block

## Usage Guidelines
- This file should be treated as read-only. Any changes should be made to the
  original repository files, not this packed version.
- When processing this file, use the file path to distinguish
  between different files in the repository.
- Be aware that this file may contain sensitive information. Handle it with
  the same level of security as you would the original repository.

## Notes
- Some files may have been excluded based on .gitignore rules and Repomix's configuration
- Binary files are not included in this packed representation. Please refer to the Repository Structure section for a complete list of file paths, including binary files
- Files matching patterns in .gitignore are excluded
- Files matching default ignore patterns are excluded
- Files are sorted by Git change count (files with more changes are at the bottom)

# Directory Structure
```
bruno-chat-chi/
  conversations/
    create conversation.yml
    folder.yml
    get conversation.yml
    search conversations.yml
  messages/
    create msg.yml
    folder.yml
    get messages.yml
    search message.yml
  users/
    folder.yml
    log.yml
    reg.yml
    search users.yml
  opencollection.yml
  tes auth.yml
cmd/
  api/
    main.go
internal/
  database/
    migrations/
      golang_chat_db.sql
    mysql.go
  entity/
    conversation.go
    message.go
    pasticipant.go
    user.go
  handler/
    conversation_handler.go
    message_handler.go
    user_handler.go
  middleware/
    auth.go
  repository/
    conversation_repository.go
    messages_repository.go
    user_repository.go
  service/
    conversation_service.go
    message_service.go
    user_service.go
pkg/
  errs/
    error.go
  jwt/
    jwt.go
  response/
    respons.go
API_CONTRACT.md
ARCHITECTURE.md
CHANGELOG.md
docker-compose.yml
go.mod
README.md
ROADMAP.md
```

# Files

## File: bruno-chat-chi/conversations/search conversations.yml
```yaml
info:
  name: search conversations
  type: http

http:
  method: GET
  url: http://localhost:8080/api/v1/conversation/search
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/messages/search message.yml
```yaml
info:
  name: search message
  type: http

http:
  method: GET
  url: http://localhost:8080/api/v1/conversation/3/message
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
​
```

## File: internal/database/migrations/golang_chat_db.sql
```sql
/*
 Navicat Premium Dump SQL

 Source Server         : micrSrv
 Source Server Type    : MySQL
 Source Server Version : 80046 (8.0.46)
 Source Host           : localhost:3306
 Source Schema         : golang_chat_db

 Target Server Type    : MySQL
 Target Server Version : 80046 (8.0.46)
 File Encoding         : 65001

 Date: 08/08/2026 16:05:37
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for conversations
-- ----------------------------
DROP TABLE IF EXISTS `conversations`;
CREATE TABLE `conversations`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `type` enum('private','group') CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `avatar_url` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_message_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for messages
-- ----------------------------
DROP TABLE IF EXISTS `messages`;
CREATE TABLE `messages`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `conversation_id` int NOT NULL,
  `sender_id` int NOT NULL,
  `body` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `sender_id`(`sender_id` ASC) USING BTREE,
  INDEX `konversasiii`(`conversation_id` ASC) USING BTREE,
  CONSTRAINT `konversasiii` FOREIGN KEY (`conversation_id`) REFERENCES `conversations` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `sender_id` FOREIGN KEY (`sender_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB AUTO_INCREMENT = 10 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for participants
-- ----------------------------
DROP TABLE IF EXISTS `participants`;
CREATE TABLE `participants`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `conversation_id` int NOT NULL,
  `user_id` int NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `konversasi`(`conversation_id` ASC) USING BTREE,
  INDEX `user_id`(`user_id` ASC) USING BTREE,
  CONSTRAINT `konversasi` FOREIGN KEY (`conversation_id`) REFERENCES `conversations` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB AUTO_INCREMENT = 6 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for users
-- ----------------------------
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `email` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `avatar_url` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

SET FOREIGN_KEY_CHECKS = 1;
```

## File: pkg/errs/error.go
```go
package errs

import (
	"net/http"
)

type AppError struct{
	Code int
	Message string
	Err error
}

func(e *AppError) Error() string{
	return e.Message
}

func NewErrInvalidRequest(mesg string) *AppError {
	return &AppError{
		Code: http.StatusBadRequest,
		Message: mesg,
		Err: nil,
	}
}

func NewErrUnauthorize(mesg string)  *AppError{
	return &AppError{
		Code: http.StatusUnauthorized,
		Message: mesg,
		Err: nil,
	}
}

func NewErrInternalServerErr(err error)  *AppError{
	return &AppError{
		Code: http.StatusInternalServerError,
		Message: "Masalah pada server, silahkan coba beberapa saat lagi",
		Err: err,
	}
}
```

## File: bruno-chat-chi/conversations/create conversation.yml
```yaml
info:
  name: create conversation
  type: http
  seq: 1

http:
  method: POST
  url: http://localhost:8080/api/v1/conversation
  headers:
    - name: Authorization
      value: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2MDg2NzAwLCJpYXQiOjE3ODYwMDAzMDB9.kTgOAS3pM0qQVBp78dE8iVU-tOC2-eKoWVtbaCEecyY
  body:
    type: json
    data: |-
      {
        "name": "grup 1",
        "type": "group",
        "ids": [1]
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/conversations/folder.yml
```yaml
info:
  name: conversations
  type: folder
  seq: 1

request: {}
```

## File: bruno-chat-chi/conversations/get conversation.yml
```yaml
info:
  name: get conversation
  type: http

http:
  method: GET
  url: http://localhost:8080/api/v1/conversation
  headers:
    - name: Authorization
      value: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoyLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2MjMyNzgwLCJpYXQiOjE3ODYxNDYzODB9.PJRJJxQDsrGDkSMvb4j_u9fr72-AFOJFXMvU5BKN7Xo
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/messages/folder.yml
```yaml
info:
  name: messages
  type: folder
  seq: 1

request: {}
```

## File: bruno-chat-chi/messages/get messages.yml
```yaml
info:
  name: get messages
  type: http
  seq: 1

http:
  method: GET
  url: http://localhost:8080/api/v1/message
  headers:
    - name: Authorization
      value: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoyLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2MjMyNzgwLCJpYXQiOjE3ODYxNDYzODB9.PJRJJxQDsrGDkSMvb4j_u9fr72-AFOJFXMvU5BKN7Xo
  body:
    type: json
    data: |-
      {
        "conversation_id": 3
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
​
```

## File: bruno-chat-chi/users/folder.yml
```yaml
info:
  name: users
  type: folder
  seq: 1

request: {}
```

## File: bruno-chat-chi/users/log.yml
```yaml
info:
  name: log
  type: http
  seq: 1

http:
  method: POST
  url: http://localhost:8080/api/v1/login
  body:
    type: json
    data: |-
      {
        "email": "sofyan@example.com",
        "password": "rahasia_banget"
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/users/reg.yml
```yaml
info:
  name: reg
  type: http

http:
  method: POST
  url: http://localhost:8080/api/v1/register
  body:
    type: json
    data: |-
      {
          "name": "Sofyan Yunus",
          "email": "sofyan@example.com",
          "password": "rahasia_banget"
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/users/search users.yml
```yaml
info:
  name: search users
  type: http

http:
  method: GET
  url: http://localhost:8080/api/v1/search?name=soso&cursor_id=3
  headers:
    - name: Authorization
      value: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2MDY0ODIxLCJpYXQiOjE3ODU5Nzg0MjF9.5zNXDQ7fIOu9dKo6Fr8vnpr1ZqvG4dPr5AVz46mZENA
  params:
    - name: name
      value: soso
      type: query
    - name: cursor_id
      value: "3"
      type: query
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/opencollection.yml
```yaml
opencollection: 1.0.0

info:
  name: api-collactions
config:
  proxy:
    inherit: true
    config:
      protocol: http
      hostname: ""
      port: ""
      auth:
        username: ""
        password: ""
      bypassProxy: ""
bundled: false
extensions:
  bruno:
    ignore:
      - node_modules
      - .git
```

## File: internal/entity/message.go
```go
package entity

import "time"

type Message struct {
	ID             uint64    `json:"id"`
	ConversationID uint64    `json:"conversation_id"`
	SenderID         uint64    `json:"sender_id"`
	Body         string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
```

## File: internal/entity/pasticipant.go
```go
package entity

import "time"

type Participant struct {
	ID             uint64    `json:"id"`
	ConversationID uint64    `json:"conversation_id"`
	UserID         uint64    `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
```

## File: internal/entity/user.go
```go
package entity

import "time"

type User struct {
	ID     	  uint64  `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Password  string  `json:"-"`
	AvatarURL *string `json:"avatar_url"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
}
```

## File: pkg/jwt/jwt.go
```go
package jwt

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type UserClaim struct {
	UserID uint64 `json:"user_id"`
	jwt.RegisteredClaims 
}

func GenerateToken(userId uint64) (string, error) {
	claims:=UserClaim{
		UserID: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24*time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: "chat-core-app",
		},
	}
	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	key:=os.Getenv("SECRET_KEY")
	signedString,err:=token.SignedString([]byte(key))
	if err != nil {
		return "", err
	}
	return signedString,nil
}
```

## File: API_CONTRACT.md
```markdown
# API Contract

## 1. REST API: Membuat Grup Obrolan
Dikelola oleh **Core Chat Service**.

*   **Endpoint:** `POST /api/v1/groups`
*   **Request Payload:**
    \`\`\`json
    {
      "name": "Grup Belajar Golang",
      "participant_ids": [1, 2]
    }
    \`\`\`
*   **Response Payload:**
    \`\`\`json
    {
      "status": "success",
      "message": "Ruangan obrolan berhasil dibentuk",
      "data": {
        "group_id": 8,
        "name": "Grup Belajar Golang",
        "created_at": "2026-08-02T17:05:00Z"
      }
    }
    \`\`\`

## 2. WebSocket: Mengirim Pesan Real-time
Dikelola oleh **WebSocket Gateway Service**.
Catatan: Identitas pengirim (`user_id`) didapatkan dari Token JWT saat proses handshake, tidak dikirim melalui payload.

*   **Request Payload (Dari Klien):**
    \`\`\`json
    {
      "action": "send_message",
      "payload": {
        "group_id": 8,
        "body": "Halo semua!"
      }
    }
    \`\`\`
```

## File: docker-compose.yml
```yaml
version: '3.8'

services:
  # 1. Mesin Database Relasional (Core)
  mysql_db:
    image: mysql:8.0
    container_name: chat_mysql
    restart: always
    environment:
      MYSQL_ROOT_PASSWORD: rootpassword
      MYSQL_DATABASE: golang_chat_db
    ports:
      - "3306:3306"
    volumes:
      - mysql_data:/var/lib/mysql
    networks:
      - chat_network

  # 2. Mesin Message Broker & In-Memory Cache (Real-time)
  redis_cache:
    image: redis:7-alpine
    container_name: chat_redis
    restart: always
    ports:
      - "6379:6379"
    networks:
      - chat_network

# Menyimpan data fisik agar tidak hilang saat container dimatikan
volumes:
  mysql_data:

# Membuat jaringan virtual agar MySQL, Redis, dan Golang nanti bisa saling sapa
networks:
  chat_network:
    driver: bridge
```

## File: README.md
```markdown
# Golang Chat Microservices Enterprise

Sistem obrolan (chat) real-time berskala besar yang dirancang menggunakan arsitektur microservices. Sistem ini dipersiapkan untuk menangani konkurensi tingkat tinggi (hingga 10.000 pengguna aktif) dengan manajemen memori yang efisien.

## 🚀 Teknologi Utama
*   **Bahasa:** Golang (Go)
*   **Database Relasional:** MySQL 8.0
*   **In-Memory Cache & Pub/Sub:** Redis 7-Alpine
*   **Message Broker:** Apache Kafka / RabbitMQ (Akan diintegrasikan)
*   **Infrastruktur Lokal:** Docker & Docker Compose

## 🛠️ Cara Menjalankan Infrastruktur Lokal
Pastikan Docker Desktop sudah menyala. Buka terminal di direktori ini dan jalankan perintah berikut untuk menghidupkan database dan cache di latar belakang:
\`\`\`bash
docker-compose up -d
\`\`\`
```

## File: bruno-chat-chi/messages/create msg.yml
```yaml
info:
  name: create msg
  type: http
  seq: 1

http:
  method: POST
  url: http://localhost:8080/api/v1/conversation/3/message
  headers:
    - name: Authorization
      value: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoyLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2MjMyNzgwLCJpYXQiOjE3ODYxNDYzODB9.PJRJJxQDsrGDkSMvb4j_u9fr72-AFOJFXMvU5BKN7Xo
  body:
    type: json
    data: |-
      {
        "sender_id": 2,
        "body": "first message"
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: bruno-chat-chi/tes auth.yml
```yaml
info:
  name: tes auth
  type: http
  seq: 1

http:
  method: GET
  url: http://localhost:8080/api/v1/profile
  headers:
    - name: Authorization
      value: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2MDY0ODIxLCJpYXQiOjE3ODU5Nzg0MjF9.5zNXDQ7fIOu9dKo6Fr8vnpr1ZqvG4dPr5AVz46mZENA
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

## File: internal/database/mysql.go
```go
package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() *sql.DB{
	dsn:="root:rootpassword@tcp(127.0.0.1:3306)/golang_chat_db?charset=utf8mb4&parseTime=True&loc=Asia%2FJakarta"
	db,err:= sql.Open("mysql",dsn)
	if err!=nil {
		log.Fatalf("Gagal membuka database, dsn salah: %v",err)
	}

	db.SetMaxOpenConns(100) //seberapa banyak yang boleh nyambung bersamaan
	db.SetMaxIdleConns(10) //seberapa kursi yang disiapin langsung
	db.SetConnMaxLifetime(5 * time.Minute) //seberapaa lama koneksi boleh nyambung, seblum diancurin
	db.SetConnMaxIdleTime(1 * time.Minute) //seberapa kama koneksi boleh nganggur
	
	err= db.Ping()
	if err!=nil {
		log.Fatalf("Gagal koneksi ke database: %v",err)
	}
	fmt.Print("Koneksi ke database mysql berhasil")
	return db
}
```

## File: internal/entity/conversation.go
```go
package entity

import "time"

type Conversation struct {
	ID            uint64  `json:"id"`
	Type          string  `json:"type"`
	Name          *string  `json:"name"`
	AvatarURL     *string `json:"avatar_url"`
	LastMessageAt time.Time    `json:"last_message_at"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}
```

## File: internal/handler/conversation_handler.go
```go
package handler

import (
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

type CreateRequest struct {
	Tipe string `json:"type"`
	Name *string `json:"name"` //kalo bikn group, userid nya kan ga pasti cuma dua, gimana ya? aku ingetnya pake ...args
	IDs []uint64 `json:"ids"`
}
	
type conversationHandler struct {
	convSrv service.ConversationService
}

func NewConversationHandler(convSrv service.ConversationService) *conversationHandler {
	return &conversationHandler{convSrv: convSrv}
}

func (ch *conversationHandler) CreateConversationTx(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// ambil request
	var createReq CreateRequest
	err:=json.NewDecoder(r.Body).Decode(&createReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")
		return 
	}

	//user yang request wajib join
	currentUser:=r.Context().Value(middleware.UserIDKey).(uint64)
	createReq.IDs = append(createReq.IDs, currentUser)
	//panggil service, ambil entity conversation baru
	newConv,err:=ch.convSrv.CreateConversationTx(
					r.Context(),
					createReq.Name,
					createReq.Tipe,
					createReq.IDs,
				)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}
	//maping data json
	data:=map[string]any{
		"conversation":newConv,
		"participants_id":createReq.IDs,
	}

	// respons created, return data new conversation dan id participants
	response.Success(w,http.StatusCreated,"Berhail membuat conversation baru",data)
}

func(ch *conversationHandler) GetConversations(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)
	conv,err:=ch.convSrv.GetConversations(r.Context(),userID)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}
	data:=map[string]any{
		"user_id":userID,
		"conversations":conv,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil semua conversations",data)
}

func(ch *conversationHandler) SearchConversations(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	keyword:=r.URL.Query().Get("keyword")
	cursorTimeStr:=r.URL.Query().Get("cursor_time")
	cursorIDStr:=r.URL.Query().Get("cursor_id")
	limitStr:=r.URL.Query().Get("limit")
	tipeStr:=r.URL.Query().Get("type")
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)

	//parse parse
	cursorID,_:=strconv.ParseUint(cursorIDStr,10,64)
	limitInt,_:=strconv.Atoi(limitStr)
	cursorTime,_:=time.Parse(time.RFC3339,cursorTimeStr)


	convs,err:=ch.convSrv.SearchConversations(r.Context(),userID,keyword,&cursorTime,&cursorID,limitInt,tipeStr)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}

	data:=map[string]any{
		"conversations":convs,
	}
	response.Success(w,http.StatusOK,"Berhasil mencari conversations by keyword",data)
}
```

## File: internal/handler/message_handler.go
```go
package handler

import (
	"chat-core/internal/middleware"
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type createReq struct{
	Body string `json:"body"`
}

type messageHandler struct {
	msgSrv service.MessageService
}

func NewMessageHandler(msgSrv service.MessageService) *messageHandler{
	return &messageHandler{msgSrv: msgSrv}
}

func (m *messageHandler) CreateMessageTx(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	// 1. ambil req
	var body createReq
	err:=json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json salah: "+err.Error())
		return 
	}
	// 2. parse parse
	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)
	SenderID:=r.Context().Value(middleware.UserIDKey).(uint64)

	// 3. hit service
	err=m.msgSrv.CreateMessageTx(r.Context(),convID,SenderID,body.Body)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}

	// 4. return
	data:=map[string]any{
		"conversation_id":convID,
		"sender_id":SenderID,
		"message":body,
	}
	response.Success(w,http.StatusCreated,"Berhasil membuat pesan baru",data)

}

func (m *messageHandler) GetMessage(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)

	limit:=r.URL.Query().Get("limit")
	cursorID:=r.URL.Query().Get("cursor_id")

	limitInt,_:=strconv.Atoi(limit)
	cursorIDInt,_:=strconv.Atoi(cursorID)
	cursorIDUint:=uint64(cursorIDInt)
	
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)
	
	msgs,err:=m.msgSrv.GetMessage(r.Context(),&cursorIDUint,&limitInt,userID,convID)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}

	data:=map[string]any{
		"user_id": userID,
		"conversation_id":convID,
		"messages": msgs,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data pesan",data)
}

func (m *messageHandler) SearchMessage(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	convIDStr:=chi.URLParam(r,"conversation_id")
	convIDInt,_:=strconv.Atoi(convIDStr)
	convID:=uint64(convIDInt)

	limit:=r.URL.Query().Get("limit")
	cursorID:=r.URL.Query().Get("cursor_id")
	keyword:=r.URL.Query().Get("keyword")

	limitInt,_:=strconv.Atoi(limit)
	cursorIDInt,_:=strconv.Atoi(cursorID)
	cursorIDUint:=uint64(cursorIDInt)
	
	userID:=r.Context().Value(middleware.UserIDKey).(uint64)
	
	msgs,err:=m.msgSrv.SearchMessage(r.Context(),&cursorIDUint,&limitInt,userID,convID,keyword)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}

	data:=map[string]any{
		"user_id": userID,
		"conversation_id":convID,
		"messages": msgs,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data pesan",data)
}
```

## File: internal/middleware/auth.go
```go
package middleware

import (
	jwtL "chat-core/pkg/jwt"
	"chat-core/pkg/response"
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ContexKey string
const UserIDKey ContexKey= "user_id"

func AuthMiddleware(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth:=r.Header.Get("Authorization")
		if auth =="" {
			response.Error(w,http.StatusUnauthorized,"Token tidak ditemukan")
			return 
		}
		
		authSlice:=strings.Split(auth, " ")
		if len(authSlice)!=2 || authSlice[0]!="Bearer" {
			response.Error(w,http.StatusUnauthorized,"Token kosong atau tidak valid: harus berawalan 'Bearer'")
			return 
		}

		tokenString:=authSlice[1]
		claims:=&jwtL.UserClaim{}
		token,err:=jwt.ParseWithClaims(tokenString,claims,func(t *jwt.Token) (any, error) {
			if _,ok:=t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil,http.ErrAbortHandler
			}
			return []byte(os.Getenv("SECRET_KEY")),nil
		})

		if err!=nil || !token.Valid{
			response.Error(w,http.StatusUnauthorized,"Token tidak valid atau kadaluarsa")
			return 
		}

		ctx:=context.WithValue(r.Context(),UserIDKey,claims.UserID)
		next.ServeHTTP(w,r.WithContext(ctx))
	})
}
```

## File: internal/repository/messages_repository.go
```go
package repository

import (
	"chat-core/pkg/response"
	"context"
	"database/sql"
)

type MessageRepository interface {
	CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error
	GetMessage(c context.Context, cursorID *uint64, limit int, convID uint64) ([]response.MessageRespons, error)
	SearchMessage(c context.Context, cursorID *uint64, limit int, convID uint64, keyword string) ([]response.MessageRespons, error)
}

type messageRepositoryImpl struct {
	db *sql.DB
}

func NewMessageImpl(db *sql.DB) MessageRepository {
	return &messageRepositoryImpl{db: db}
}

// SearchMessage implements [MessageRepository].
func (m *messageRepositoryImpl) SearchMessage(c context.Context, cursorID *uint64, limit int, convID uint64, keyword string) ([]response.MessageRespons, error) {
	var arg []any
	var qr string

	if cursorID == nil {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=? and body like ?
				order by id desc
				limit ?
		`
		arg = append(arg, convID,"%"+keyword+"%", limit)
	} else {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=? and id < ? and body like ?
				order by id desc
				limit ?
			`
		arg = append(arg, convID,"%"+keyword+"%", *cursorID, limit)
	}

	rows, err := m.db.QueryContext(c, qr, arg...)
	if err != nil {
		return nil, err
	}
	var messages []response.MessageRespons
	for rows.Next() {
		var message response.MessageRespons
		err := rows.Scan(
			&message.ID,
			&message.SenderID,
			&message.Body,
			&message.CreatedAt,
			&message.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, nil
}

// GetMessage implements [MessageRepository].
func (m *messageRepositoryImpl) GetMessage(c context.Context, cursorID *uint64, limit int, convID uint64) ([]response.MessageRespons, error) {
	var arg []any
	var qr string
	if cursorID == nil {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=?
				order by id desc
				limit ?
		`
		arg = append(arg, convID, limit)
	} else {
		qr = `select id, sender_id, body, created_at, updated_at
				from messages 
				where conversation_id=? and id < ?
				order by id desc
				limit ?
			`
		arg = append(arg, convID, *cursorID, limit)
	}

	rows, err := m.db.QueryContext(c, qr, arg...)
	if err != nil {
		return nil, err
	}
	var messages []response.MessageRespons
	for rows.Next() {
		var message response.MessageRespons
		err := rows.Scan(
			&message.ID,
			&message.SenderID,
			&message.Body,
			&message.CreatedAt,
			&message.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, nil
}

// CreateMessageTx implements [MessageRepository].
func (m *messageRepositoryImpl) CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error {
	tx, err := m.db.BeginTx(c, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qr := "insert into messages(conversation_id, sender_id, body) values (?,?,?)"
	_, err = tx.ExecContext(c, qr, convID, senderID, body)
	if err != nil {
		return err
	}
	qr2 := "update conversations set last_message_at=CURRENT_TIMESTAMP where id=?"
	_, err = tx.ExecContext(c, qr2, convID)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}
	return nil
}
```

## File: internal/repository/user_repository.go
```go
package repository

import (
	"chat-core/internal/entity"
	"context"
	"database/sql"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User,error)
}

type userRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(db *sql.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

// CreateUser implements [UserRepository].
func (u *userRepositoryImpl) CreateUser(ctx context.Context, user *entity.User) error {
	qry := "insert into users(name,email,password,avatar_url) values (?,?,?,?)"
	rslt, err := u.db.ExecContext(ctx, qry, user.Name, user.Email, user.Password, user.AvatarURL)
	if err != nil {
		return err
	}
	id, err := rslt.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint64(id)
	return nil
}

// FindByEmail implements [UserRepository].
func (u *userRepositoryImpl) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var usr entity.User
	qr := "select id, name, email, password, deleted_at from users where email=?"
	err := u.db.QueryRowContext(ctx, qr, email).Scan( //kalo result 0, langsung lempar eror
		&usr.ID,
		&usr.Name,
		&usr.Email,
		&usr.Password,
		&usr.DeletedAt,
	)
	if err != nil { //eror terbagi jadi dua case
		if err == sql.ErrNoRows { //1. kalo emailnya ga dipake
			return nil, nil
		}
		return nil, err //2. dan kalo querynya salah
	}
	return &usr, nil //kalo querynya bener
}

// SearchUsers implements [UserRepository].
func (u *userRepositoryImpl) SearchUsers(c context.Context, name string,  cursorID uint64, limit int) (*[]entity.User,error) {
	qr:="select id,name, email, avatar_url from users where id > ? and (name like ? or email like ?)order by id asc limit ?"
	rows,err:=u.db.QueryContext(c,qr,cursorID,"%"+name+"%","%"+name+"%",limit)
	if err != nil { //kalo query context tidak return eror kalo gada data yang ditemukan
		return nil, err
	}

	defer rows.Close()
	var users []entity.User=make([]entity.User, 0,limit)

	for rows.Next(){
		var user entity.User
		
		err:=rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.AvatarURL,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return &users,nil
}
```

## File: internal/service/conversation_service.go
```go
package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"context"
	"strings"
	"time"
)

type ConversationService interface {
	CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (*entity.Conversation, error)
	GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error)
	SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error)
}

type conversationServiceImpl struct {
	convRepo repository.ConversationRepository
}

func NewConversationServiceImpl(convRepo repository.ConversationRepository) ConversationService {
	return &conversationServiceImpl{convRepo: convRepo}
}

// SearchConversations implements [ConversationService].
func (cs *conversationServiceImpl) SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error) {
	keyword=strings.TrimSpace(keyword)
	if limit==0 {
		limit=20
	}
	if cursorTime.IsZero() {
		cursorTime=nil
	}
	if *cursorID==0 {
		cursorID=nil
	}
	tipe=strings.TrimSpace(tipe)
	if tipe!="" && tipe!="group" && tipe!="private" {
		return nil,	errs.NewErrInvalidRequest("Forrmat filter salah")
	}
	
	convs,err:=cs.convRepo.SearchConversations(c,userID,keyword,cursorTime,cursorID,limit,tipe)
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return convs,nil
}

// GetConversations implements [ConversationService].
func (cs *conversationServiceImpl) GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error) {
	convs,err:=cs.convRepo.GetConversations(c, userID)
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return convs,nil
}

// CreateConversationTx implements [ConversationService].
func (cs *conversationServiceImpl) CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (*entity.Conversation, error) {
	if tipe != "private" && tipe != "group" {
		return nil, errs.NewErrInvalidRequest("Format tipe salah")
	}

	if name != nil && *name == "" {
		name = nil
	}

	if tipe == "group" && name == nil {
		return nil, errs.NewErrInvalidRequest("Conversation bertipe group harus memiliki nama")
	}

	idNew, err := cs.convRepo.CreateConversationTx(c, name, tipe, ids)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	var newConversation entity.Conversation
	newConversation.ID = idNew
	newConversation.Name = name
	newConversation.Type = tipe

	return &newConversation, nil
}
```

## File: internal/service/message_service.go
```go
package service

import (
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"context"
	"strings"
)

type MessageService interface {
	CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error
	GetMessage(c context.Context, cursorID *uint64, limit *int, userID uint64, convID uint64) ([]response.MessageRespons, error)
	SearchMessage(c context.Context, cursorID *uint64, limit *int,userID uint64, convID uint64, keyword string) ([]response.MessageRespons, error)
}

type messageServiceImpl struct {
	megRepo  repository.MessageRepository
	convRepo repository.ConversationRepository
}

func NewMessageServiceImp(megRepo repository.MessageRepository, convRepo repository.ConversationRepository) MessageService {
	return &messageServiceImpl{megRepo: megRepo, convRepo: convRepo}
}

// SearchMessage implements [MessageService].
func (m *messageServiceImpl) SearchMessage(c context.Context, cursorID *uint64, limit *int,userID uint64, convID uint64, keyword string) ([]response.MessageRespons, error) {
	exst := m.convRepo.GetExistByUserID(c, convID, userID)
	if !exst {
		return nil, errs.NewErrUnauthorize("Unauthorization: Anda bukan bagian dari conversation tersebut")
	}
	if *cursorID <= 0 {
		cursorID = nil
	}
	if *limit <= 0 {
		*limit = 20
	}
	keyword=strings.TrimSpace(keyword)
	msgs,err:=m.megRepo.SearchMessage(c, cursorID, *limit,convID,keyword) //karna limit sudah pasti punya nilai
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return msgs, nil
}

// GetMessage implements [MessageService].
func (m *messageServiceImpl) GetMessage(c context.Context, cursorID *uint64, limit *int, userID uint64, convID uint64) ([]response.MessageRespons, error) {
	exst := m.convRepo.GetExistByUserID(c, convID, userID)
	if !exst {
		return nil, errs.NewErrUnauthorize("Unauthorization: Anda bukan bagian dari conversation tersebut")
	}
	if *cursorID <= 0 {
		cursorID = nil
	}
	if *limit <= 0 {
		*limit = 20
	}
	
	msgs,err:=m.megRepo.GetMessage(c, cursorID, *limit, convID) //karna limit sudah pasti punya nilai
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return msgs,nil
}

// CreateMessageTx implements [MessageService].
func (m *messageServiceImpl) CreateMessageTx(c context.Context, convID uint64, senderID uint64, body string) error {
	body = strings.TrimSpace(body) //hapus spasi di awal atau di akhir, jadi clear
	if body == "" {
		return errs.NewErrInvalidRequest("Body tidak boleh kosong")
	}

	err:=m.megRepo.CreateMessageTx(c, convID, senderID, body)
	if err != nil {
		return errs.NewErrInternalServerErr(err)
	}
	return nil
}
```

## File: ARCHITECTURE.md
```markdown
# Arsitektur Sistem (Microservices)

Sistem ini dipecah menjadi beberapa komponen independen yang saling berkomunikasi:

1.  **API Gateway:** Titik masuk utama untuk semua request HTTP dari klien.
2.  **WebSocket Gateway Service:** Dibangun dengan Golang murni. Bertugas menahan koneksi TCP/WebSocket yang terbuka agar klien terus terhubung tanpa membebani RAM secara berlebihan.
3.  **Core Chat Service:** Mengelola logika bisnis utama (membuat grup, validasi, dan penyimpanan ke MySQL).
4.  **Message Broker:** Jembatan komunikasi antar-servis agar pesan dari satu server WebSocket bisa disiarkan ke server WebSocket lainnya, sekaligus mendistribusikan *event* pembuatan data baru.
5.  **Search & Indexing Service (Elasticsearch):** Servis independen yang membaca aliran data dari Message Broker (misal: saat *user* baru mendaftar atau pesan baru dikirim), lalu mengindeksnya agar pencarian jutaan baris teks berjalan dalam hitungan milidetik.
6.  **Push Notification Service:** Worker di latar belakang yang menembak API Firebase Cloud Messaging (FCM) / APNs untuk mengirim notifikasi ke pengguna yang sedang *offline*.
```

## File: ROADMAP.md
```markdown
# Peta Jalan Pengembangan (Roadmap SDLC)

Proyek ini dikembangkan secara bertahap dengan memecah kompleksitas domain menjadi fase-fase berikut:

- [x] **Fase 1: System Design & Data Modeling**
  - [x] Merancang ERD (Entity Relationship Diagram)
  - [x] Menetapkan arsitektur microservices dan infrastruktur Docker.
- [x] **Fase 2: Core Domain Implementation**
  - [x] Membangun struktur direktori standar (cmd/, internal/, pkg/)
  - [x] Membangun operasi CRUD dasar dan REST API Gateway.
  - [x] Membangun WebSocket Gateway Service dengan Goroutines.
- [x] **Fase 3: Security & Access Control**
  - [x] Menerapkan Autentikasi Login.
  - [x] Mengunci identitas menggunakan Token JWT.
- [ ] **Fase 4: Optimasi & Enhancements**
  - [ ] Mengimplementasikan Filtering, Searching, dan Pagination pada riwayat pesan.
- [ ] **Fase 5: Analytics & Reporting**
  - [ ] Membangun modul laporan untuk pihak manajemen (Owner) menggunakan agregasi SQL.
- [ ] **Fase 6: Gateway & Deployment**
  - [ ] Mengonfigurasi CORS agar API bisa ditangkap oleh Frontend.
  - [ ] Menyiapkan variabel lingkungan (.env).
  - [ ] Memindahkan sistem ke server hosting atau VPS.
```

## File: internal/handler/user_handler.go
```go
package handler

import (
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type RegisterRequest struct{
	Name string `json:"name"`
	Email string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

type PaginateRequest struct{
	CursorID uint64 `json:"cursor_id"`
	Limit int `json:"limit"`
}

type userHandler struct {
	usrSrv service.UserService
}

func NewUserHandler(usrSrv service.UserService) *userHandler {
	return &userHandler{usrSrv: usrSrv}
}

func(h *userHandler) Register(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-type", "application/json")
	var regReq RegisterRequest

	err:=json.NewDecoder(r.Body).Decode(&regReq)
	if err!=nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")	
		return 
	}
	usr,err:=h.usrSrv.RegisterUser(r.Context(),regReq.Name,regReq.Email,regReq.Password)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}

	response.Success(w,http.StatusCreated,"Register pengguna berhasil",usr)
}

func(h *userHandler) Login(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var logReq LoginRequest
	err:=json.NewDecoder(r.Body).Decode(&logReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")
		return 
	}
	jwt,err:=h.usrSrv.LoginUser(r.Context(),logReq.Email,logReq.Password)
	if err != nil {
		response.Error(w,http.StatusInternalServerError,err.Error())
		return 
	}
	data:=map[string]string{
		"token":jwt,
	}
	response.Success(w,http.StatusOK,"Berhasil login",data)

}

func(h *userHandler) Search(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	// yang diambil dari query sudah pasti bertipe string
	name:=r.URL.Query().Get("name")
	cursorID:=r.URL.Query().Get("cursor_id")
	limit:=r.URL.Query().Get("limit")

	// parse parse dulu
	cursorIDUint,_:=strconv.ParseUint(cursorID,10,64)
	limitInt,_:=strconv.Atoi(limit)

	users,err:=h.usrSrv.SearchUsers(r.Context(),name,cursorIDUint,limitInt)
	if err != nil {
		var appErr *errs.AppError		
		if errors.As(err, &appErr) {
			response.Error(w, appErr.Code, appErr.Message)
			return 
		}
		// Fallback Jaga-jaga: Jika error-nya bukan dari errs.AppError, jangan sampai server mati!
		response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan sistem yang tidak terduga")
		return 
	}
	response.Success(w,http.StatusOK,"Berhasil mencari users",users)
}
```

## File: internal/repository/conversation_repository.go
```go
package repository

import (
	"chat-core/pkg/response"
	"context"
	"database/sql"
	"time"
)

type ConversationRepository interface {
	CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (uint64, error)
	GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error)
	GetExistByUserID(c context.Context, convID uint64, userID uint64) bool
	SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error)
}

type conversationRepositoryImpl struct {
	db *sql.DB
}

func NewCreateConversationImpl(db *sql.DB) ConversationRepository {
	return &conversationRepositoryImpl{db: db}
}

// SearchConversations implements [ConversationRepository].
func (cr *conversationRepositoryImpl) SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error) {
	sql := `select
			c.id,
			c.type,
			coalesce(c.name, u.name) as display_name,
			coalesce(c.avatar_url, u.avatar_url) as display_avatar,
			m.sender_id,
			m.body,
			c.last_message_at
			from conversations c
			join participants p_me on p_me.conversation_id=c.id 
				and p_me.user_id = ?
			left join participants p_oth on p_oth.conversation_id=c.id
				and p_oth.user_id != ? and c.type="private"
			left join messages m on m.conversation_id=c.id and m.id=(
					select max(ms.id) from messages ms where ms.conversation_id=c.id
				) 
			left join users u on u.id=p_oth.user_id
			where coalesce(c.name, u.name) like ?
		`
	
	var args []any
	args = append(args, userID,userID,"%"+keyword+"%")

	if cursorID!=nil && cursorTime!=nil{
		sql+=" and (c.last_message_at,c.id) < (?,?)" //tupel cursor, membungkus kedua kolom tersebut di dalam kurung agar MySQL mengevaluasinya sebagai satu kesatuan
		args = append(args, *cursorTime,*cursorID) //kalo ke sql, kirim value nya jangan pointernya
	}
	if tipe!="" {
		sql+=" and c.type=?"
		args = append(args, tipe)
	}

	sql+=" order by c.last_message_at desc, c.id desc limit ?"
	args = append(args, limit)

	rows,err:=cr.db.QueryContext(c,sql,args...)
	if err != nil {
		return nil, err
	}
	var convs []response.ConversationRespons
	for rows.Next(){
		var conv response.ConversationRespons
		err := rows.Scan(
			&conv.ID,
			&conv.Type,
			&conv.DisplayName,
			&conv.DisplayAvatar,
			&conv.SenderID,
			&conv.LastMessageText,
			&conv.LastMessageAt,
		)
		if err != nil {
			return nil, err
		}
		convs = append(convs, conv)
	}
	return convs, err
}

// GetConversations implements [ConversationRepository].
func (cr *conversationRepositoryImpl) GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error) {
	sql := `select
		c.id,
		c.type,
		coalesce(c.name, u.name) as display_name,
		coalesce(c.avatar_url, u.avatar_url) as display_avatar,
		m.sender_id,
		m.body,
		c.last_message_at
		from conversations c
		join participants p_me on p_me.conversation_id=c.id 
			and p_me.user_id = ?
		left join participants p_oth on p_oth.conversation_id=c.id
			and p_oth.user_id != ? and c.type="private"
		left join messages m on m.conversation_id=c.id and m.id=(
				select max(ms.id) from messages ms where ms.conversation_id=c.id
			) 
		left join users u on u.id=p_oth.user_id
		order by c.last_message_at desc`

	rows, err := cr.db.QueryContext(c, sql, userID, userID)
	if err != nil {
		return nil, err
	}
	var convs []response.ConversationRespons
	for rows.Next() {
		var conv response.ConversationRespons
		err := rows.Scan(
			&conv.ID,
			&conv.Type,
			&conv.DisplayName,
			&conv.DisplayAvatar,
			&conv.SenderID,
			&conv.LastMessageText,
			&conv.LastMessageAt,
		)
		if err != nil {
			return nil, err
		}
		convs = append(convs, conv)
	}
	return convs, err
}

// CreateConversationTx implements [ConversationRepository].
func (cr *conversationRepositoryImpl) CreateConversationTx(c context.Context, name *string, tipe string, ids []uint64) (uint64, error) {
	tx, err := cr.db.BeginTx(c, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	qr := "insert into conversations(name, type) values (?,?)"
	rslt, err := tx.ExecContext(c, qr, name, tipe)
	if err != nil {
		return 0, err
	}
	// ambil id baru dari insert conversation
	idNew, err := rslt.LastInsertId()
	if err != nil {
		return 0, err
	}

	qr2 := "insert into participants(conversation_id, user_id) values (?,?)"
	for i := 0; i < len(ids); i++ {
		_, err := tx.ExecContext(c, qr2, uint64(idNew), ids[i])
		if err != nil {
			return 0, err
		}
	}

	// akhir dari db transaction
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return uint64(idNew), nil
}

func (cr *conversationRepositoryImpl) GetExistByUserID(c context.Context, convID uint64, userID uint64) bool {
	qr := "select id from participants where conversation_id=? and user_id=?"
	var id uint64
	err := cr.db.QueryRowContext(c, qr, convID, userID).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return false
		}
	}
	return true
}
```

## File: internal/service/user_service.go
```go
package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/jwt"
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User, error)
	LoginUser(c context.Context, email string, password string) (string, error)
	SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User, error)
}

type userServiceImp struct {
	repo repository.UserRepository
}

func NewUserServiceImp(repo repository.UserRepository) UserService {
	return &userServiceImp{repo: repo}
}

// RegisterUser implements [UserService].
func (u *userServiceImp) RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User, error) {
	existUser, err := u.repo.FindByEmail(c, email)
	if err != nil { //kalo ada eror
		return nil, errors.New("Gagal memeriksa database: " + err.Error())
	}
	if existUser != nil { // kalo hasilnya ketemu, artinya ada duplikasi
		// return nil, errors.New("Email telah terdaftar. Silahkan login atau gunakan email lain")
		return nil, errs.NewErrInvalidRequest("Email telah terdaftar. Silahkan login atau gunakan email lain")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("Gagal generate password: " + err.Error())
	}

	var usr entity.User
	usr.Name = name
	usr.Email = email
	usr.Password = string(hash)
	err = u.repo.CreateUser(c, &usr)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return &usr, nil
}

func (u *userServiceImp) LoginUser(c context.Context, email string, password string) (string, error) {
	user, err := u.repo.FindByEmail(c, email)
	if err != nil {
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}
	if user == nil { // kalo hasilnya ketemu, artinya ada duplikasi
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}

	signedString, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return "", errs.NewErrInternalServerErr(err)
	}
	return signedString, nil
}

// SearchUsers implements [UserService].
func (u *userServiceImp) SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User, error) {
	if limit<=0 {
		limit=10
	}
	if limit>100 {
		limit=100
	}
	name= strings.TrimSpace(name)
	//cursorid ga perlu di pointer, karena query kita id > ?
	users,err:=u.repo.SearchUsers(c,name,cursorID,limit) 
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return users,nil
}
```

## File: pkg/response/respons.go
```go
package response

import (
	"encoding/json"
	"net/http"
	"time"
)

type APIRespons struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ConversationRespons struct{
	ID uint64 `json:"id"`
	Type string `json:"type"`
	DisplayName string `json:"display_name"`
	DisplayAvatar *string `json:"display_avatar"`
	SenderID *uint64 `json:"sender_id"`
	LastMessageText *string `json:"last_message_text"`
	LastMessageAt time.Time `json:"last_message_at"`
}

type MessageRespons struct {
	ID             uint64    `json:"id"`
	SenderID         uint64    `json:"sender_id"`
	Body         string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func Success(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIRespons{
		Status: "success",
		Message: msg,
		Data: data,
	})
}
func Error(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIRespons{
		Status: "error",
		Message: msg,
	})
}
```

## File: go.mod
```
module chat-core

go 1.26.3

require (
	github.com/go-chi/chi/v5 v5.3.1
	github.com/go-sql-driver/mysql v1.10.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	golang.org/x/crypto v0.54.0 // indirect
)
```

## File: cmd/api/main.go
```go
package main

import (
	"chat-core/internal/database"
	"chat-core/internal/handler"
	mdd "chat-core/internal/middleware"
	"chat-core/internal/repository"
	"chat-core/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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
		fmt.Println("Warning: File .env tidak ditemukan, menggunakan variabel sistem")
	}
	//load koneksi database
	db:=database.ConnectDB()

	userR:=repository.NewUserRepositoryImpl(db)
	userS:=service.NewUserServiceImp(userR)
	userH:=handler.NewUserHandler(userS)
	
	convR:=repository.NewCreateConversationImpl(db)
	convS:=service.NewConversationServiceImpl(convR)
	convH:=handler.NewConversationHandler(convS)

	msgR:=repository.NewMessageImpl(db)
	msgS:=service.NewMessageServiceImp(msgR,convR)
	msgH:=handler.NewMessageHandler(msgS)

	//load koneksi router
	r := chi.NewRouter()
	r.Use(middleware.Logger)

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
	})

	//buka jalur komunikasi
	fmt.Println("\nserver menyala di 8080")
	err=http.ListenAndServe(":8080",r)
	if err != nil {
		fmt.Println("Gagal menyalakan server: ",err)
	}
}
```

## File: CHANGELOG.md
```markdown
# Changelog (Catatan Rilis)

## [Unreleased] - Sprint 1 & Core Domain
### Ditambahkan

**[2026-08-02]**
- Inisiasi server HTTP menggunakan router murni `go-chi/chi` dengan *middleware logger*.
- Pembuatan struktur brankas direktori standar (`cmd/`, `internal/`, `pkg/`).

**[2026-08-03]**
- Konfigurasi *Connection Pool* MySQL di `internal/database/mysql.go` dengan prinsip perlindungan *Fail-Fast* pada kunci kontak utama.
- Perancangan skema basis data fisik murni (`.sql`) dengan aturan *constraint* relasional (`CASCADE` & `SET NULL`) dan skenario *soft delete*.
- Pembuatan cetakan *struct* Entitas (`User`, `Conversation`, `Message`, `Participant`) di `internal/entity/`.
- Inisiasi kerangka *Repository Pattern* menggunakan kontrak *Interface* untuk lapisan data.

**[2026-08-04]**
- Implementasi `UserService` dengan enkripsi *password* menggunakan pustaka `bcrypt`.
- Pembuatan `UserHandler` untuk menerima *request* registrasi (JSON) dan menghubungkannya dengan *Service*.
- Pembuatan *package helper* global `pkg/response` untuk standardisasi format JSON API (Success & Error).
- Implementasi pemuat konfigurasi `.env` menggunakan pustaka `godotenv`.
- Pembuatan fungsi *helper* `jwt.GenerateToken` untuk menerbitkan JSON Web Token.
- Implementasi `UserService` dan `UserHandler` untuk fitur Login pengguna.
- Implementasi `AuthMiddleware` untuk memvalidasi token dan mengekstraksi `Context` pengguna.
- Integrasi perlindungan *endpoint* (contoh: `/api/v1/profile`) menggunakan grup `chi.Router`.

**[2026-08-06]**
- Implementasi pencarian pengguna berdasarkan nama atau email di `UserRepository` menggunakan klausa `LIKE` dan `OR`.
- Implementasi arsitektur *Cursor-Based Pagination* (`cursor_id` dan `limit`) pada lapisan *Repository* dan *Service* untuk mencegah beban berlebih pada memori.
- Pembuatan *endpoint* `GET /api/v1/search` pada `UserHandler` dengan penanganan ekstraksi *URL Query Parameter*.
- Modifikasi entitas `Conversation` dengan penggunaan tipe *pointer* (`*string`) untuk mengelola nilai `NULL` secara akurat pada MySQL.
- Implementasi *Database Transaction* (ACID) menggunakan `*sql.Tx` pada `ConversationRepository` untuk mencegah anomali data (rumah hantu) saat membuat ruang obrolan dan menambahkan peserta.
- Implementasi `ConversationService` dengan kemampuan injeksi dinamis *array* peserta agar mendukung pembuatan *private chat* dan *group chat* melalui satu fungsi.
- Pembuatan *endpoint* `POST /api/v1/conversation` dengan pengamanan injeksi *Context* JWT, memastikan pembuat *request* selalu tergabung sebagai partisipan obrolan.

**[2026-08-08]**
- Implementasi fitur `GetConversations` (Inbox) pada `ConversationRepository` menggunakan SQL *Multiple Join* yang dioptimalkan untuk membedakan logika penamaan *private chat* dan *group chat*.
- Penambahan fungsi `GetConversations` pada lapisan *Service* dan *Handler*.
- Standardisasi respons API dengan penanganan nilai `NULL` SQL menggunakan tipe data *pointer* pada *struct* `ConversationRespons`.

**[2026-08-08]**
- Implementasi *Database Transaction* pada `MessageRepository` untuk fitur pengiriman pesan, memastikan tabel `messages` dan pembaruan `last_message_at` di tabel `conversations` berjalan secara atomik (ACID).
- Pembuatan `MessageService` dengan logika validasi pembersihan karakter spasi kosong (*trim space*) pada teks pesan.
- Implementasi `MessageHandler` dan *endpoint* `POST /api/v1/message` dengan pengamanan identitas pengirim berbasis ekstraksi JWT *Context* untuk mencegah manipulasi ID (*Sender Injection*).

**[2026-08-08]**
- Refaktor arsitektur API `GetMessage` ke standar RESTful menggunakan *Path Parameter* (`/conversation/{id}/message`) untuk identitas *resource* dan *Query Parameter* untuk *cursor pagination*.
- Penyempurnaan *defensive programming* pada ekstraksi URL parameter di *Handler* dengan konversi tipe data yang aman dan injeksi nilai bawaan (*fallback*).
- **Penyelesaian Fase 2 (Core Domain Implementation):** Alur operasional obrolan dari autentikasi, pembuatan ruang, hingga pengiriman dan pemuatan riwayat pesan telah beroperasi penuh secara *end-to-end*.

**[2026-08-09]**
- Implementasi fitur pencarian Inbox (`SearchConversations`) menggunakan klausa `LIKE` dan `COALESCE` untuk menangani pencarian nama grup maupun *private chat* secara dinamis.
- Penerapan arsitektur *Strangler Pattern* dengan memisahkan *endpoint* pencarian (`/conversation/search`) dari pengambilan obrolan utama untuk menjaga stabilitas *Core Domain*.
- Implementasi *Tuple Pagination* tingkat lanjut (`last_message_at`, `id`) pada MySQL untuk mencegah anomali data (*Jumping Cursor* dan *Collision Bug*) saat menyaring obrolan.
- Penambahan teknik *Defensive Programming* di lapisan *Service* untuk menetralisir *Zero Value* dari kursor waktu (*timestamp*).
```
