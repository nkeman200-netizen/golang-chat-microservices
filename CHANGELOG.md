# Changelog (Catatan Rilis)

## [Unreleased] - Sprint 1 (Inisiasi Infrastruktur Kode)
### Ditambahkan
- Inisiasi server HTTP menggunakan router murni `go-chi/chi` dengan *middleware logger*.
- Pembuatan struktur brankas direktori standar (`cmd/`, `internal/`, `pkg/`).
- Konfigurasi *Connection Pool* MySQL di `internal/database/mysql.go` dengan prinsip perlindungan *Fail-Fast* pada kunci kontak utama.
- Perancangan skema basis data fisik murni (`.sql`) dengan aturan *constraint* relasional (`CASCADE` & `SET NULL`) dan skenario *soft delete*.
- Pembuatan cetakan *struct* Entitas (`User`, `Conversation`, `Message`, `Participant`) di `internal/entity/`.
- Inisiasi kerangka *Repository Pattern* menggunakan kontrak *Interface* untuk lapisan data.