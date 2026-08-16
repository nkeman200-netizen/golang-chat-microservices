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
.md/
  API_CONTRACT.md
  ARCHITECTURE.md
  CHANGELOG.md
  PRODUCTION.md
  README.md
  ROADMAP.md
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
  websocket/
    bagbag.yml
    folder.yml
    janan.yml
    sofyan.yml
    tes.yml
  opencollection.yml
  tes auth.yml
cmd/
  api/
    main.go
  websocket/
    main.go
internal/
  database/
    migrations/
      golang_chat_db.sql
    mysql.go
    redis.go
  entity/
    conversation.go
    message.go
    pasticipant.go
    user.go
  handler/
    analytic_handler.go
    conversation_handler.go
    message_handler.go
    user_handler.go
  middleware/
    auth.go
  repository/
    analytic_repository.go
    conversation_repository.go
    messages_repository.go
    user_repository.go
  service/
    analytic_service.go
    conversation_service.go
    message_service.go
    user_service.go
  websocket/
    client.go
    hub.go
pkg/
  errs/
    error.go
  jwt/
    jwt.go
  response/
    respons.go
docker-compose.yml
go.mod
```

# Files

## File: .md/API_CONTRACT.md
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

## File: .md/ARCHITECTURE.md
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

## File: .md/PRODUCTION.md
```markdown
# Panduan Rilis Produksi (Production Readiness)

Dokumen ini memuat standar operasi dan arsitektur yang wajib dipenuhi sebelum sistem dipublikasikan ke peladen produksi (VPS atau Hosting)[cite: 7].

## 1. Keamanan & Jaringan (Security & Networking)
* **WSS & HTTPS:** Komunikasi WebSocket wajib dialihkan ke protokol WSS, dan REST API ke HTTPS. Hal ini krusial untuk mengenkripsi Token JWT yang disisipkan melalui URL (*Query Parameter*) agar tidak dapat disadap.
* **CORS (Cross-Origin Resource Sharing):** Mengonfigurasi CORS pada API Gateway agar sistem hanya mengizinkan *request* yang sah dari aplikasi *Frontend* yang telah ditentukan[cite: 7].
* **Redaction Log:** *Middleware logger* harus dikonfigurasi ulang (disensor) agar tidak mencetak token otorisasi ke dalam terminal peladen.

## 2. Isolasi Kredensial (Environment)
* Menyiapkan variabel lingkungan (`.env`) yang diisolasi secara ketat di peladen produksi[cite: 7]. File ini dilarang keras masuk ke dalam repositori publik.
* Kredensial *database* dan *Secret Key* untuk JWT harus menggunakan *string* kriptografi tingkat tinggi.

## 3. Orkestrasi Microservices
Sistem ini memecah beban melalui arsitektur komponen independen[cite: 8]:
* **API Gateway & Core Chat Service:** Menangani seluruh *request* HTTP dan logika bisnis (membuat grup, validasi, dan penyimpanan MySQL)[cite: 8].
* **WebSocket Gateway Service:** Bertugas menahan koneksi TCP/WebSocket secara persisten agar tidak membebani RAM[cite: 8].
* **Message Broker:** Jembatan komunikasi antar-servis agar pesan dari satu *server* WebSocket bisa disiarkan ke *server* WebSocket lainnya[cite: 8].

## 4. Integrasi Latar Belakang (Background Workers)
* **Push Notification Service:** *Worker* di latar belakang yang menembak API Firebase Cloud Messaging (FCM) / APNs untuk mengirim notifikasi ke pengguna yang sedang *offline*[cite: 8].
* **Search & Indexing Service (Elasticsearch):** Servis independen yang membaca aliran data dari Message Broker untuk mengindeks pencarian teks jutaan baris dalam hitungan milidetik[cite: 8].
```

## File: .md/README.md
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

## File: .md/ROADMAP.md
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
- [x] **Fase 4: Optimasi & Enhancements**
  - [x] Mengimplementasikan Filtering, Searching, dan Pagination pada riwayat pesan.
- [x] **Fase 5: Analytics & Reporting**
  - [x] Membangun modul laporan untuk pihak manajemen (Owner) menggunakan agregasi SQL.
- [ ] **Fase 6: Gateway & Deployment**
  - [ ] Mengonfigurasi CORS agar API bisa ditangkap oleh Frontend.
  - [ ] Menyiapkan variabel lingkungan (.env).
  - [ ] Memindahkan sistem ke server hosting atau VPS.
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

## File: bruno-chat-chi/messages/folder.yml
```yaml
info:
  name: messages
  type: folder
  seq: 1

request: {}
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

## File: bruno-chat-chi/users/folder.yml
```yaml
info:
  name: users
  type: folder
  seq: 1

request: {}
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

## File: bruno-chat-chi/websocket/bagbag.yml
```yaml
info:
  name: bagbag
  type: websocket
  seq: 1

websocket:
  url: ws://localhost:8081/api/v1/ws?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJyb2xlIjoiYWRtaW4iLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2ODY2NjUyLCJpYXQiOjE3ODY3ODAyNTJ9.FO6Ph458tcuIjYvJ9Z8sj1Aw_q-Qik-6XvznCBrj8Qc
  message:
    type: json
    data: |-
      {
        "conversation_id": 3,
        "text": "balasan spam dari bagbag"
      }
  auth: inherit

settings:
  timeout: 0
  keepAliveInterval: 0
​
```

## File: bruno-chat-chi/websocket/folder.yml
```yaml
info:
  name: websocket
  type: folder
  seq: 1

request: {}
```

## File: bruno-chat-chi/websocket/janan.yml
```yaml
info:
  name: janan
  type: websocket
  seq: 1

websocket:
  url: ws://localhost:8081/api/v1/ws?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjozLCJyb2xlIjoidXNlciIsImlzcyI6ImNoYXQtY29yZS1hcHAiLCJleHAiOjE3ODY4NjczOTQsImlhdCI6MTc4Njc4MDk5NH0.Zzlt_XDvS5ZI6nDyp0ry4a6BpY_Hl2qVE_-yWEXH8g8
  message:
    type: json
    data: |-
      {
        "conversation_id": 3,
        "text": "tes gagal"
      }
  auth: inherit

settings:
  timeout: 0
  keepAliveInterval: 0
​
```

## File: bruno-chat-chi/websocket/sofyan.yml
```yaml
info:
  name: sofyan
  type: websocket
  seq: 1

websocket:
  url: ws://localhost:8081/api/v1/ws?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJyb2xlIjoiYWRtaW4iLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2OTE4MzM5LCJpYXQiOjE3ODY4MzE5Mzl9.ecKf-yXY4ZdcJollNtULi2NXxypeugHCDKl33Y0WGMg
  message:
    type: json
    data: |-
      {
         "conversation_id": 3,
         "text": "tes 4 unmarshal dari sofyan"
      }
  auth: inherit

settings:
  timeout: 0
  keepAliveInterval: 0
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

## File: internal/database/redis.go
```go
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

## File: internal/handler/analytic_handler.go
```go
package handler

import (
	"chat-core/internal/service"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type DailyMessagesVolume struct{
	DateStart time.Time `json:"date_start"`
	DateEnd time.Time `json:"date_end"`
}

type AnalyticHandler struct {
	anlSrv service.AnalyticService
}

func NewAnalyticHandlerImpl(anlSrv service.AnalyticService) *AnalyticHandler{
	return &AnalyticHandler{anlSrv: anlSrv}
}

func(h *AnalyticHandler) DailyMessagesVolume(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var dlyReq DailyMessagesVolume
	err:=json.NewDecoder(r.Body).Decode(&dlyReq)
	if err != nil {
		response.Error(w,http.StatusBadRequest,"Invalid json format")
		return 
	}

	volume,err:=h.anlSrv.DailyMessagesVolume(r.Context(),dlyReq.DateStart,dlyReq.DateEnd)
	if err != nil {
		var appErr *errs.AppError //ambil structnya, bukan salinannya
		if errors.As(err,&appErr) { //kiirmkan value structnya, bukan pointernya
			response.Error(w,appErr.Code,appErr.Message)
			return 
		}

		response.Error(w,http.StatusInternalServerError,"Terjadi kesalah yang tidak terduga")
		return
	}

	data:=map[string]int{
		"volume":volume,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil daily messages volume analytic",data)

}

func(h *AnalyticHandler) TopActiveConversations(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	topActives,err:=h.anlSrv.TopActiveConversations(r.Context())
	if err != nil {
		var appErr *errs.AppError //ambil structnya, bukan salinannya
		if errors.As(err,&appErr) { //kiirmkan value structnya, bukan pointernya
			response.Error(w,appErr.Code,appErr.Message)
			return 
		}

		response.Error(w,http.StatusInternalServerError,"Terjadi kesalah yang tidak terduga")
		return
	}

	data:=map[string]any{
		"top_active_conversations":topActives,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data top active conversations",data)

}

func(h *AnalyticHandler) UserGrowthAndAdoption(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")

	userAnalytics,err:=h.anlSrv.UserGrowthAndAdoption(r.Context())
	if err != nil {
		var appErr *errs.AppError //ambil structnya, bukan salinannya
		if errors.As(err,&appErr) { //kiirmkan value structnya, bukan pointernya
			response.Error(w,appErr.Code,appErr.Message)
			return 
		}

		response.Error(w,http.StatusInternalServerError,"Terjadi kesalah yang tidak terduga")
		return
	}

	data:=map[string]any{
		"user_analytics":userAnalytics,
	}
	response.Success(w,http.StatusOK,"Berhasil mengambil data user analytic",data)
}
```

## File: internal/service/analytic_service.go
```go
package service

import (
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/response"
	"context"
	"time"
)

type AnalyticService interface {
	DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error)
	TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error)
	UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error)
}

type analyticServiceImpl struct {
	anltRepo repository.AnalyticRepository
}

func NewAnalyticServiceImpl(anltRepo repository.AnalyticRepository) AnalyticService {
	return &analyticServiceImpl{anltRepo: anltRepo}
}

// DailyMessagesVolume implements [AnalyticService].
func (a *analyticServiceImpl) DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error) {
	if dateStart.IsZero() { //start tgl 4
		dateStart=time.Now()
	}
	if dateEnd.IsZero() { //end tgl 10
		dateEnd=dateStart.AddDate(0,0,1)
	}
	if dateEnd.Before(dateStart) { //date star & end sudah pasti isi
		dateEnd=dateStart.AddDate(0,0,1)
	}

	valoume,err:=a.anltRepo.DailyMessagesVolume(c,dateStart,dateEnd)
	if err != nil {
		return 0,errs.NewErrInternalServerErr(err)
	}
	return valoume,nil
}

// TopActiveConversations implements [AnalyticService].
func (a *analyticServiceImpl) TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error) {
	analConvs,err:=a.anltRepo.TopActiveConversations(c)
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return analConvs,nil
}

// UserGrowthAndAdoption implements [AnalyticService].
func (a *analyticServiceImpl) UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error) {
	analConv,err:=a.anltRepo.UserGrowthAndAdoption(c)
	if err != nil {
		return nil,errs.NewErrInternalServerErr(err)
	}
	return analConv,nil
}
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

## File: .md/CHANGELOG.md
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

**[2026-08-09]**
- Implementasi modul *Custom Error* (`pkg/errs/AppError`) untuk memisahkan logika status kode HTTP dari lapisan *Service*, mempertahankan prinsip *Clean Architecture*.
- Refaktor mekanisme penanganan *error* di seluruh *Handler* (User, Conversation, Message) menggunakan `errors.As` untuk mencegah ancaman *Panic Crash* akibat kegagalan *Type Assertion*.
- Perbaikan *bug* ekstraksi JSON *payload* primitif pada *endpoint* `CreateMessageTx` menggunakan *struct request* standar.
- Implementasi *endpoint* pencarian teks pesan (`GET /conversation/{id}/message/search`) menggunakan kombinasi *Path Parameter* dan *Query Parameter* dengan arsitektur *Cursor-Based Pagination* yang aman dari anomali.
- **Penyelesaian Fase 4 (Optimasi & Enhancements):** Seluruh pilar *Searching*, *Filtering*, dan *Pagination* tingkat lanjut untuk Inbox dan Riwayat Pesan telah beroperasi dengan standar keamanan level industri.

**[2026-08-10]**
- **Penyelesaian Fase 5 (Analytics & Reporting):** Implementasi agregasi SQL (`COUNT`, `GROUP BY`, `COALESCE`) untuk metrik Dasbor Volume Pesan Harian, Obrolan Teraktif, dan Adopsi Pengguna.
- Implementasi arsitektur *Role-Based Access Control* (RBAC) dengan penambahan properti `Role` pada entitas `User` dan injeksi *payload* ke dalam JWT *claims*.
- Pembuatan *middleware* pengamanan bertingkat (`AuthMiddlewareAdmin`) untuk memblokir akses selain admin ke *endpoint* analitik.
- Pemisahan alur registrasi (`RegisterUser` dan `RegisterAdmin`) pada lapisan *Service* dan *Handler* untuk menjaga *Business Logic*, dengan tetap menerapkan *DRY Principle* pada fungsi `CreateUser` di *Repository*.
- Penambalan kutu (bug) fatal pada kueri `FindByEmail` yang sebelumnya gagal memuat parameter `role` ke dalam alur autentikasi *login*.

**[2026-08-10]**
- **Penyelesaian Fase 6 (Gateway & Deployment):** Pembersihan *hardcode* pada kredensial *database* dan *port* server dengan mengimplementasikan pembacaan *Environment Variables* (`.env`).
- Pemasangan *middleware* CORS (`go-chi/cors`) pada API Gateway untuk mengizinkan akses lintas domain (*Cross-Origin*) dari aplikasi *Frontend*, menjadikan API siap untuk lingkungan produksi.

**[2026-08-15]**
- Membangun struktur *concurrency* dasar menggunakan `Hub` dan `Client`.
- Mengimplementasikan `ReadPump` dan `WritePump` untuk transmisi data *real-time*.
- Menambahkan fitur *Heartbeat* (Ping-Pong) untuk mendeteksi *Zombie Connection* dan membersihkan RAM.
- Membuat *endpoint* Jabat Tangan `/api/v1/ws` menggunakan `gorilla/websocket`.

**[2026-08-15]**
- Menambal celah *memory leak* pada WebSocket `Hub` dengan mengimplementasikan pembatalan *context timeout* manual di dalam *infinite loop*.
- Mengamankan seluruh *Connection Pool* MySQL dengan memastikan penutupan baris data (`defer rows.Close()`) pada modul Pesan, Analitik, dan Obrolan.

**[2026-08-16]**
- Melakukan transisi arsitektur dari *Monolith* ke *Microservices-ready* dengan mengintegrasikan Redis Pub/Sub.
- Memisahkan tugas *WebSocket Hub* menjadi *Publisher* (Penyiar) dan *Subscriber* (Pendengar).
- Mengganti *In-Memory Cache* lokal dengan struktur data *Set* pada Redis Terpusat (O(1) *Lookup* & *Anti-Duplication*).
- Menerapkan *Context Timeout Isolation* untuk mencegah matinya *Goroutine Subscribe* saat terjadi kegagalan basis data.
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
        "ids": [2]
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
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

## File: bruno-chat-chi/users/reg.yml
```yaml
info:
  name: reg
  type: http
  seq: 1

http:
  method: POST
  url: http://localhost:8080/api/v1/register
  body:
    type: json
    data: |-
      {
          "name": "janjan",
          "email": "janan@example.com",
          "password": "rahasia_banget"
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

## File: internal/entity/user.go
```go
package entity

import "time"

type User struct {
	ID     	  uint64  `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Password  string  `json:"-"`
	Role  string  `json:"role"`
	AvatarURL *string `json:"avatar_url"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
}
```

## File: internal/repository/analytic_repository.go
```go
package repository

import (
	"chat-core/pkg/response"
	"context"
	"database/sql"
	"time"
)

type AnalyticRepository interface {
	DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error)
	TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error)
	UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error)
}

type analyticRepositoryImpl struct {
	db *sql.DB
}

func NewAnalyticRepositoryImpl(db *sql.DB) AnalyticRepository {
	return &analyticRepositoryImpl{db: db}
}

// DailyMessagesVolume implements [AnalyticRepository].
func (a *analyticRepositoryImpl) DailyMessagesVolume(c context.Context, dateStart time.Time, dateEnd time.Time) (int, error) {
	qr:="select count(*) from messages where created_at >= ? and created_at <= ?"
	rows:=a.db.QueryRowContext(c,qr,dateStart,dateEnd)

	var count int
	err:=rows.Scan(&count)
	if err!=nil {
		return 0,err
	}
	return count,nil
}

// TopActiveConversations implements [AnalyticRepository].
func (a *analyticRepositoryImpl) TopActiveConversations(c context.Context) (*[]response.AnalyticConversationRespons, error) {
	qr:=`SELECT 
			c.id, 
			COALESCE(c.name, 'Private Chat') AS conversation_name, 
			COUNT(m.id) AS message_count
		FROM conversations c
		JOIN messages m ON c.id = m.conversation_id
		GROUP BY c.id
		ORDER BY message_count DESC
		LIMIT 5`

	rows,err:=a.db.QueryContext(c,qr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var convs []response.AnalyticConversationRespons
	for rows.Next(){
		var conv response.AnalyticConversationRespons
		err:=rows.Scan(
			&conv.ID,
			&conv.DisplayName,
			&conv.CountMessage,
		)
		if err != nil {
			return nil, err
		}

		convs=append(convs, conv)
	}

	return &convs,nil
}

// UserGrowthAndAdoption implements [AnalyticRepository].
func (a *analyticRepositoryImpl) UserGrowthAndAdoption(c context.Context) (*response.UserGrowthAndAdoptionRespons, error) {
	var rsp response.UserGrowthAndAdoptionRespons
	
	qr:="SELECT COUNT(*) AS total_users FROM users"
	err:=a.db.QueryRowContext(c,qr).Scan(&rsp.TotalUsers)
	if err!=nil{
		return nil,err
	}
	
	qr2:="SELECT COUNT(DISTINCT sender_id) AS active_users FROM messages"
	err=a.db.QueryRowContext(c,qr2).Scan(&rsp.ActiveUsers)

	if err!=nil{
		return nil,err
	}

	return &rsp,nil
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
	Role string `json:"role"`
	jwt.RegisteredClaims 
}

func GenerateToken(userId uint64, role string) (string, error) {
	claims:=UserClaim{
		UserID: userId,
		Role: role,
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
        "email": "janan@example.com",
        "password": "rahasia_banget"
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
​
```

## File: bruno-chat-chi/websocket/tes.yml
```yaml
info:
  name: tes
  type: websocket
  seq: 1

websocket:
  url: ws://localhost:8081/api/v1/ws?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJyb2xlIjoiYWRtaW4iLCJpc3MiOiJjaGF0LWNvcmUtYXBwIiwiZXhwIjoxNzg2ODY2NjUyLCJpYXQiOjE3ODY3ODAyNTJ9.FO6Ph458tcuIjYvJ9Z8sj1Aw_q-Qik-6XvznCBrj8Qc
  message:
    type: json
    data: |-
      {
        "conversation_id": 1,
        "text": "asdfads"
      }
  auth: inherit

settings:
  timeout: 0
  keepAliveInterval: 0
```

## File: cmd/websocket/main.go
```go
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

func AuthMiddlewareAdmin(next http.Handler) http.Handler{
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

		if claims.Role!= "admin" {
			response.Error(w,http.StatusUnauthorized,"Akses ditolak")
			return 
		}
		if err!=nil || !token.Valid{
			response.Error(w,http.StatusUnauthorized,"Token tidak valid atau kadaluarsa")
			return 
		}

		ctx:=context.WithValue(r.Context(),UserIDKey,claims.UserID)
		next.ServeHTTP(w,r.WithContext(ctx))
	})
}
```

## File: internal/websocket/client.go
```go
package websocket

import (
	"chat-core/internal/service"
	jwtL "chat-core/pkg/jwt"
	"chat-core/pkg/response"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

const(
	// batas waktu sebelum kita anggap disconnect
	pongWait = time.Second * 60
	// lama waktu mengirim status connect 
	pingPeriod = (pongWait * 9) / 10 // 60-6=54
	maxMessageSize = 512
)

type MessagePayload struct{
	UserID uint64 `json:"user_id"`
	ConversationID uint64 `json:"conversation_id"`
	Text string `json:"text"`
}

var upgrade=websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	hub  *Hub
	send chan *MessagePayload
	conn *websocket.Conn
	user uint64
	msgService service.MessageService
	convServise service.ConversationService
}

func(c *Client) ReadPump(){
	defer func ()  {
		c.hub.unregister<-c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(appData string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for{
		_,msg,err:=c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,websocket.CloseGoingAway,websocket.CloseAbnormalClosure,websocket.CloseNormalClosure){
				slog.Error("Error read message", "user_id", c.user, "error", err)
			}
			break
		}
		var payload MessagePayload
		err=json.Unmarshal(msg,&payload)
		if err != nil {
			slog.Error("Fungsi unmarshal gagal", "user_id", c.user, "error", err)
			continue
		}
		payload.UserID=c.user

		ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
		defer cancel()
		if exist:=c.convServise.GetExistByUserID(ctx,payload.ConversationID,payload.UserID); !exist {
			slog.Warn("Unauthorization access attempt", "user_id", payload.UserID, "target_conversation_id", payload.ConversationID)
			break
		}
		err=c.msgService.CreateMessageTx(ctx,payload.ConversationID,payload.UserID,payload.Text)
		if err != nil {
			c.conn.WriteMessage(websocket.CloseInternalServerErr,nil)
			slog.Error("Gagal menyimpan pesan ke database", "user_id", payload.UserID, "conversation_id", payload.ConversationID, "error", err)
			return 
		}
		c.hub.broadcast<-&payload
	}
}

func(c *Client) WritePump(){
	ticker:=time.NewTicker(pingPeriod)
	defer func ()  {
		c.conn.Close()	
		ticker.Stop()
	}()

	
	for{
		select {
		case payload,ok:=<-c.send: //send pesan
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage,[]byte{})
				return 
			}
			msgPayload,_:=json.Marshal(payload)
			err:=c.conn.WriteMessage(websocket.TextMessage,msgPayload)
			if err != nil {
				return 
			}
		case <-ticker.C://ping pong heartBeat
			c.conn.SetWriteDeadline(time.Now().Add(pingPeriod))
			err:=c.conn.WriteMessage(websocket.PingMessage,nil)
			if err != nil {
				return 
			}
		}
	}
}

func ServeWS(convServise service.ConversationService,msg service.MessageService,hub *Hub,w http.ResponseWriter, r *http.Request){
	tokenStr:=r.URL.Query().Get("token")
	claims:=&jwtL.UserClaim{}
	token,err:=jwt.ParseWithClaims(tokenStr,claims,func(t *jwt.Token) (any, error) {
		if _,ok:=t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil,http.ErrAbortHandler
		}
		return []byte(os.Getenv("SECRET_KEY")),nil
	})
	
	if err!=nil || !token.Valid{
		response.Error(w,http.StatusUnauthorized,"Token tidak valid atau kadaluarsa")
		return 
	}

	conn,err:=upgrade.Upgrade(w,r,nil)
	if err != nil {
		slog.Error("Gagal upgrade ke websocket", "error", err)
		return
	}
	client:=&Client{
		hub: hub,
		conn: conn,
		send: make(chan *MessagePayload,256),
		user: claims.UserID,
		msgService: msg,
		convServise: convServise,
	}
	hub.register <- client

	go client.WritePump()
	go client.ReadPump()
}
```

## File: internal/websocket/hub.go
```go
package websocket

import (
	"chat-core/internal/service"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Hub struct {
	broadcast  chan *MessagePayload
	register   chan *Client
	unregister chan *Client
	clients    map[*Client]bool
	convs       service.ConversationService
	redisClient *redis.Client
}

func NewHub(convs service.ConversationService,redisClient *redis.Client) *Hub {
	return &Hub{
		broadcast:  make(chan *MessagePayload),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    map[*Client]bool{},
		convs: convs,
		redisClient: redisClient,
	}
}

func (h *Hub) Run() {
	go h.ListenPubSub()
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			_, bool := h.clients[client]
			if bool {
				delete(h.clients, client)
				close(client.send)
			}
		case payload := <-h.broadcast:
			ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
			pub,err:=json.Marshal(payload)
			if err != nil {
				slog.Error("Eror pada json marshal publish","conversation_id",payload.ConversationID,"error",err)
				cancel()
				continue 
			}
			
			h.redisClient.Publish(ctx,"chat_channel",pub)
			cancel()
		}
	}
}


func (h *Hub) ListenPubSub(){
	c:=context.Background()
	pubSub:=h.redisClient.Subscribe(c,"chat_channel")
	for msg := range pubSub.Channel(){ 
		var payload MessagePayload
		data:=[]byte(msg.Payload)
		if err:=json.Unmarshal(data,&payload);err!=nil{
			slog.Error("Eror pada unmarshal listenPubSub ","payload_raw",msg.Payload,"error",err.Error())
			continue
		}
		key:=fmt.Sprintf("conversation:%d:participants",payload.ConversationID)

		exist:=h.redisClient.Exists(c,key).Val() //cek apakah key sudah ada di cache blm
		if exist==0 { // kalo blm, tambahin
			cx,cancel:=context.WithTimeout(c,3*time.Second)
			prts,err:=h.convs.GetParticipantsByConversationID(cx,payload.ConversationID)
			if err != nil {
				slog.Error("Error convService ListenPubSub", "conversation_id", payload.ConversationID, "error", err)
				cancel()
				continue
			}
			for _,pID := range prts{
				h.redisClient.SAdd(c,key,pID.UserID)
			}
			h.redisClient.Expire(c,key,24*time.Hour)
			cancel()
		}
		
		prtIDStr,err:=h.redisClient.SMembers(c,key).Result() // kalo ada, langsung pake
		if err != nil {
			slog.Error("Error pada SMembers listenPubSub", "key", key, "error", err)
			continue
		}

		participantsMap:=make(map[uint64]bool)
		for _,id := range prtIDStr{
			idUint,_:=strconv.ParseUint(id,10,64)
			participantsMap[idUint]=true
		}
		
		for client := range h.clients{
			_,ditemukan:=participantsMap[client.user] //pencarian dalam map
			if ditemukan { //ditemukan
				client.send<-&payload
			}
		}
	}
}
```

## File: internal/database/mysql.go
```go
package database

import (
	"database/sql"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() *sql.DB{
	dsn:=os.Getenv("DSN")
	db,err:= sql.Open("mysql",dsn)
	if err!=nil {
		slog.Error("Gagal membuka database, DSN salah", "error", err)
		os.Exit(1)
	}

	db.SetMaxOpenConns(100) //seberapa banyak yang boleh nyambung bersamaan
	db.SetMaxIdleConns(10) //seberapa kursi yang disiapin langsung
	db.SetConnMaxLifetime(5 * time.Minute) //seberapaa lama koneksi boleh nyambung, seblum diancurin
	db.SetConnMaxIdleTime(1 * time.Minute) //seberapa kama koneksi boleh nganggur
	
	err= db.Ping()
	if err!=nil {
		slog.Error("Gagal koneksi (Ping) ke database MySQL", "error", err)
		os.Exit(1)
	}
	slog.Info("Koneksi ke database MySQL berhasil")	
	return db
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
	qry := "insert into users(name,email,password,avatar_url,role) values (?,?,?,?,?)"
	rslt, err := u.db.ExecContext(ctx, qry, user.Name, user.Email, user.Password, user.AvatarURL,user.Role)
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
	qr := "select id, name, email, password, deleted_at,role from users where email=?"
	err := u.db.QueryRowContext(ctx, qr, email).Scan( //kalo result 0, langsung lempar eror
		&usr.ID,
		&usr.Name,
		&usr.Email,
		&usr.Password,
		&usr.DeletedAt,
		&usr.Role,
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
	return *msgs, nil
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
	return *msgs,nil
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

func(h *userHandler) RegisterAdmin(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-type", "application/json")
	var regReq RegisterRequest

	err:=json.NewDecoder(r.Body).Decode(&regReq)
	if err!=nil {
		response.Error(w,http.StatusBadRequest,"Format json tidak valid")	
		return 
	}
	usr,err:=h.usrSrv.RegisterAdmin(r.Context(),regReq.Name,regReq.Email,regReq.Password)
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
	GetMessage(c context.Context, cursorID *uint64, limit int, convID uint64) (*[]response.MessageRespons, error)
	SearchMessage(c context.Context, cursorID *uint64, limit int, convID uint64, keyword string) (*[]response.MessageRespons, error)
}

type messageRepositoryImpl struct {
	db *sql.DB
}

func NewMessageImpl(db *sql.DB) MessageRepository {
	return &messageRepositoryImpl{db: db}
}

// SearchMessage implements [MessageRepository].
func (m *messageRepositoryImpl) SearchMessage(c context.Context, cursorID *uint64, limit int, convID uint64, keyword string) (*[]response.MessageRespons, error) {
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
	defer rows.Close()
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
	return &messages, nil
}

// GetMessage implements [MessageRepository].
func (m *messageRepositoryImpl) GetMessage(c context.Context, cursorID *uint64, limit int, convID uint64) (*[]response.MessageRespons, error) {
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
	defer rows.Close()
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
	return &messages, nil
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

## File: internal/service/user_service.go
```go
package service

import (
	"chat-core/internal/entity"
	"chat-core/internal/repository"
	"chat-core/pkg/errs"
	"chat-core/pkg/jwt"
	"context"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	RegisterUser(c context.Context, name string, email string, rawPassword string) (*entity.User, error)
	LoginUser(c context.Context, email string, password string) (string, error)
	SearchUsers(c context.Context, name string, cursorID uint64, limit int) (*[]entity.User, error)
	RegisterAdmin(c context.Context, name string, email string, rawPassword string) (*entity.User, error)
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
		return nil, errs.NewErrInternalServerErr(err)
	}
	if existUser != nil { // kalo hasilnya ketemu, artinya ada duplikasi
		// return nil, errors.New("Email telah terdaftar. Silahkan login atau gunakan email lain")
		return nil, errs.NewErrInvalidRequest("Email telah terdaftar. Silahkan login atau gunakan email lain")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}

	var usr entity.User
	usr.Name = name
	usr.Email = email
	usr.Role="user"
	usr.Password = string(hash)
	err = u.repo.CreateUser(c, &usr)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return &usr, nil
}

// RegisterUser implements [UserService].
func (u *userServiceImp) RegisterAdmin(c context.Context, name string, email string, rawPassword string) (*entity.User, error) {
	existUser, err := u.repo.FindByEmail(c, email)
	if err != nil { //kalo ada eror
		return nil, errs.NewErrInternalServerErr(err)
	}
	if existUser != nil { // kalo hasilnya ketemu, artinya ada duplikasi
		// return nil, errors.New("Email telah terdaftar. Silahkan login atau gunakan email lain")
		return nil, errs.NewErrInvalidRequest("Email telah terdaftar. Silahkan login atau gunakan email lain")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}

	var usr entity.User
	usr.Name = name
	usr.Email = email
	usr.Role="admin"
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
	//compare/bandingkan password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errs.NewErrUnauthorize("Email atau password salah")
	}

	signedString, err := jwt.GenerateToken(user.ID,user.Role)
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

type ParticipantsRepons struct{
	UserID         uint64    `json:"user_id"`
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

type AnalyticConversationRespons struct{
	ID uint64 `json:"id"`
	DisplayName string `json:"display_name"`
	CountMessage int `json:"count"`
}

type UserGrowthAndAdoptionRespons struct{
	TotalUsers int `json:"total_users"`
	ActiveUsers int `json:"active_users"`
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
	GetConversations(c context.Context, userID uint64) (*[]response.ConversationRespons, error)
	GetExistByUserID(c context.Context, convID uint64, userID uint64) bool
	SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) (*[]response.ConversationRespons, error)
	GetParticipantsByConversationID(c context.Context, convID uint64) ([]response.ParticipantsRepons, error)
}

type conversationRepositoryImpl struct {
	db *sql.DB
}

func NewCreateConversationImpl(db *sql.DB) ConversationRepository {
	return &conversationRepositoryImpl{db: db}
}

// GetParticipantsByConversationID implements [ConversationRepository].
func (cr *conversationRepositoryImpl) GetParticipantsByConversationID(c context.Context, convID uint64) ([]response.ParticipantsRepons, error) {
	qr:="select user_id from participants where conversation_id=?"
	rows,err:=cr.db.QueryContext(c,qr,convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prts []response.ParticipantsRepons
	for rows.Next(){
		var prt response.ParticipantsRepons
		rows.Scan(
			&prt.UserID,
		)
		prts = append(prts, prt)
	}
	return prts,nil
}

// SearchConversations implements [ConversationRepository].
func (cr *conversationRepositoryImpl) SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) (*[]response.ConversationRespons, error) {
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
	args = append(args, userID, userID, "%"+keyword+"%")

	if cursorID != nil && cursorTime != nil {
		sql += " and (c.last_message_at,c.id) < (?,?)" //tupel cursor, membungkus kedua kolom tersebut di dalam kurung agar MySQL mengevaluasinya sebagai satu kesatuan
		args = append(args, *cursorTime, *cursorID)    //kalo ke sql, kirim value nya jangan pointernya
	}
	if tipe != "" {
		sql += " and c.type=?"
		args = append(args, tipe)
	}

	sql += " order by c.last_message_at desc, c.id desc limit ?"
	args = append(args, limit)

	rows, err := cr.db.QueryContext(c, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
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
	return &convs, err
}

// GetConversations implements [ConversationRepository].
func (cr *conversationRepositoryImpl) GetConversations(c context.Context, userID uint64) (*[]response.ConversationRespons, error) {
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
	defer rows.Close()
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
	return &convs, err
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
	GetParticipantsByConversationID(c context.Context, convID uint64) ([]response.ParticipantsRepons, error)
	GetExistByUserID(c context.Context, convID uint64, userID uint64) bool
}

type conversationServiceImpl struct {
	convRepo repository.ConversationRepository
}

func NewConversationServiceImpl(convRepo repository.ConversationRepository) ConversationService {
	return &conversationServiceImpl{convRepo: convRepo}
}

// GetExistByUserID implements [ConversationService].
func (cs *conversationServiceImpl) GetExistByUserID(c context.Context, convID uint64, userID uint64) bool {
	return cs.convRepo.GetExistByUserID(c,convID,userID)
}

// GetParticipantsByConversationID implements [ConversationService].
func (cs *conversationServiceImpl) GetParticipantsByConversationID(c context.Context, convID uint64) ([]response.ParticipantsRepons, error) {
	prts, err := cs.convRepo.GetParticipantsByConversationID(c, convID)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return prts, nil
}

// SearchConversations implements [ConversationService].
func (cs *conversationServiceImpl) SearchConversations(c context.Context, userID uint64, keyword string, cursorTime *time.Time, cursorID *uint64, limit int, tipe string) ([]response.ConversationRespons, error) {
	keyword = strings.TrimSpace(keyword)
	if limit == 0 {
		limit = 20
	}
	if cursorTime.IsZero() {
		cursorTime = nil
	}
	if *cursorID == 0 {
		cursorID = nil
	}
	tipe = strings.TrimSpace(tipe)
	if tipe != "" && tipe != "group" && tipe != "private" {
		return nil, errs.NewErrInvalidRequest("Forrmat filter salah")
	}

	convs, err := cs.convRepo.SearchConversations(c, userID, keyword, cursorTime, cursorID, limit, tipe)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return *convs, nil
}

// GetConversations implements [ConversationService].
func (cs *conversationServiceImpl) GetConversations(c context.Context, userID uint64) ([]response.ConversationRespons, error) {
	convs, err := cs.convRepo.GetConversations(c, userID)
	if err != nil {
		return nil, errs.NewErrInternalServerErr(err)
	}
	return *convs, nil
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
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-chi/cors v1.2.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/redis/go-redis/v9 v9.22.0 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	golang.org/x/crypto v0.54.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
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

	userR:=repository.NewUserRepositoryImpl(db)
	userS:=service.NewUserServiceImp(userR)
	userH:=handler.NewUserHandler(userS)
	
	convR:=repository.NewCreateConversationImpl(db)
	convS:=service.NewConversationServiceImpl(convR)
	convH:=handler.NewConversationHandler(convS)

	msgR:=repository.NewMessageImpl(db)
	msgS:=service.NewMessageServiceImp(msgR,convR)
	msgH:=handler.NewMessageHandler(msgS)

	anlyR:=repository.NewAnalyticRepositoryImpl(db)
	anlyS:=service.NewAnalyticServiceImpl(anlyR)
	anlyH:=handler.NewAnalyticHandlerImpl(anlyS)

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
```
