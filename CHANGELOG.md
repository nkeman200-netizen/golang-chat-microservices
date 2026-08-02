# Changelog (Catatan Rilis)

## [Unreleased] - Sprint 1 (Inisiasi Infrastruktur Kode)
### Ditambahkan
- Inisiasi server HTTP menggunakan router murni `go-chi/chi` dengan *middleware logger*.
- Pembuatan struktur brankas direktori standar (`cmd/`, `internal/`, `pkg/`).
- Konfigurasi *Connection Pool* MySQL di `internal/database/mysql.go` dengan prinsip perlindungan *Fail-Fast* pada kunci kontak utama.