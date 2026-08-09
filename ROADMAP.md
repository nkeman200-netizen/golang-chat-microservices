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
- [ ] **Fase 5: Analytics & Reporting**
  - [ ] Membangun modul laporan untuk pihak manajemen (Owner) menggunakan agregasi SQL.
- [ ] **Fase 6: Gateway & Deployment**
  - [ ] Mengonfigurasi CORS agar API bisa ditangkap oleh Frontend.
  - [ ] Menyiapkan variabel lingkungan (.env).
  - [ ] Memindahkan sistem ke server hosting atau VPS.