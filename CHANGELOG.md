# Changelog (Catatan Rilis)

## [Unreleased] - Sprint 1 (Inisiasi Infrastruktur Kode)
### Ditambahkan
- Inisiasi server HTTP menggunakan router murni `go-chi/chi` dengan *middleware logger*.
- Pembuatan struktur brankas direktori standar (`cmd/`, `internal/`, `pkg/`).
- Konfigurasi *Connection Pool* MySQL di `internal/database/mysql.go` dengan prinsip perlindungan *Fail-Fast* pada kunci kontak utama.
- Perancangan skema basis data fisik murni (`.sql`) dengan aturan *constraint* relasional (`CASCADE` & `SET NULL`) dan skenario *soft delete*.
- Pembuatan cetakan *struct* Entitas (`User`, `Conversation`, `Message`, `Participant`) di `internal/entity/`.
- Inisiasi kerangka *Repository Pattern* menggunakan kontrak *Interface* untuk lapisan data.
- Implementasi `UserService` dengan enkripsi *password* menggunakan pustaka `bcrypt`.
- Pembuatan `UserHandler` untuk menerima *request* registrasi (JSON) dan menghubungkannya dengan *Service*.
- Pembuatan *package helper* global `pkg/response` untuk standardisasi format JSON API (Success & Error).
- Implementasi pemuat konfigurasi `.env` menggunakan pustaka `godotenv`.
- Pembuatan fungsi *helper* `jwt.GenerateToken` untuk menerbitkan JSON Web Token.
- Implementasi `UserService` dan `UserHandler` untuk fitur Login pengguna.
- Implementasi `AuthMiddleware` untuk memvalidasi token dan mengekstraksi `Context` pengguna.
- Integrasi perlindungan *endpoint* (contoh: `/api/v1/profile`) menggunakan grup `chi.Router`.
- Implementasi pencarian pengguna berdasarkan nama atau email di `UserRepository` menggunakan klausa `LIKE` dan `OR`.
- Implementasi arsitektur *Cursor-Based Pagination* (`cursor_id` dan `limit`) pada lapisan *Repository* dan *Service* untuk mencegah beban berlebih pada memori.
- Pembuatan *endpoint* `GET /api/v1/search` pada `UserHandler` dengan penanganan ekstraksi *URL Query Parameter*.