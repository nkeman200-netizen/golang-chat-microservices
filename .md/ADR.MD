# Architecture Decision Records (ADR)

## ADR 001: Transisi ke Event Sourcing & CQRS dengan Apache Kafka
**Tanggal:** 2026-08-16
**Status:** Diterima

### Konteks & Masalah
Dalam arsitektur *Monolith* (Fase 1-4), setiap pesan yang dikirim oleh pengguna langsung disimpan ke MySQL oleh REST API secara sinkronus. Seiring bertambahnya pengguna (skala besar), MySQL berpotensi menjadi *bottleneck* (sumbatan), dan jika koneksi terputus saat menyimpan, data pesan bisa hilang selamanya (*Data Loss*). Selain itu, sistem pengulangan (*retry*) dari klien dapat menyebabkan pesan tersimpan ganda (duplikasi).

### Alternatif yang Dipertimbangkan
1. **Model A (Basic Async):** REST API mem-publish *event* ke Kafka, *Worker* menyimpan ke DB. (Risiko: Duplikasi pesan jika klien menekan tombol kirim berkali-kali).
2. **Model B (Transactional Outbox):** Menyimpan ke DB terlebih dahulu di tabel khusus, lalu menyiarkan ke Kafka. (Risiko: MySQL tetap menjadi *bottleneck* utama).
3. **Model C (Event Sourcing murni + Idempotensi):** Kafka menjadi *Source of Truth*. API bertindak sebagai penembak *Event* (Command), Redis memblokir *request* ganda, dan MySQL hanya digunakan untuk membaca data (Read Model).

### Keputusan (Decision)
Kita memilih **Model C (Event Sourcing & CQRS)** dipadukan dengan **Redis Idempotency Gatekeeper**.

### Konsekuensi (Trade-offs)
* **Positif:** 100% *Data Guarantee* (pesan tidak akan hilang walau DB mati). Sistem kebal terhadap duplikasi pesan akibat *network retry*. API akan merespons super cepat karena tidak menunggu proses *disk I/O* MySQL.
* **Negatif:** Kompleksitas sistem meningkat drastis. Harus me- *refactor* fungsi `CreateMessageTx` dan membangun Goroutine khusus (*Worker*) sebagai Proyektor data ke MySQL.