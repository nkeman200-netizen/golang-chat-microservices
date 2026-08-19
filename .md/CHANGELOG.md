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

**[2026-08-16]**
- Menambahkan mesin Apache Kafka sebagai *Message Broker* utama pada infrastruktur *microservices* menggunakan Docker Compose.
- Menerapkan arsitektur KRaft pada Kafka untuk mengeliminasi dependensi Zookeeper.

**[2026-08-17]**
- Menerapkan arsitektur CQRS dan *Event Sourcing* pada modul pengiriman pesan menggunakan Apache Kafka.
- Mengimplementasikan Gerbang Idempotensi menggunakan Redis `SetNX` (`X-Idempotency-Key`) untuk mencegah anomali duplikasi pesan akibat *network retry*.
- Membangun `Kafka Worker` independen menggunakan goroutine untuk memproyeksikan data ke MySQL secara asinkronus (Write Model).
- Mengonversi `MessageHandler` menjadi murni *Event Publisher* yang membalas *request* secara instan dengan status `202 Accepted`.
- Menerapkan pola *Envelope JSON* pada *Worker* untuk menyiarkan status `success` dan `error` ke Redis Pub/Sub, memisahkan secara total jalur *Command* (REST API) dan *Query* (WebSocket).

**[2026-08-19]**
- Melakukan *refactoring* pada komunikasi Redis Pub/Sub dengan mengimplementasikan Go Generics (`EnvelopePattern[T any]`) untuk memastikan *Type Safety* saat *marshal/unmarshal* JSON.
- Memisahkan pendengar WebSocket (Hub) menjadi dua jalur independen: `ListenPubSub` untuk pesan dan `ListenConversationPubSub` untuk obrolan, mengeliminasi beban MySQL saat mendistribusikan notifikasi grup baru.
- Mengimplementasikan isolasi *Context Timeout* menggunakan *Closure* pada `MessageWorker` dan `ConversationWorker` untuk menjamin keamanan dari *Memory Leak*.