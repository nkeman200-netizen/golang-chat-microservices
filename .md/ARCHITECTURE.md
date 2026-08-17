# Arsitektur Sistem (Microservices)

Sistem ini dipecah menjadi beberapa komponen independen yang saling berkomunikasi:

1.  **API Gateway:** Titik masuk utama untuk semua request HTTP dari klien.
2.  **WebSocket Gateway Service:** Dibangun dengan Golang murni. Bertugas menahan koneksi TCP/WebSocket yang terbuka agar klien terus terhubung tanpa membebani RAM secara berlebihan.
3.  **Core Chat Service:** Mengelola logika bisnis utama (membuat grup, validasi, dan penyimpanan ke MySQL).
4.  **Message Broker:** Jembatan komunikasi antar-servis agar pesan dari satu server WebSocket bisa disiarkan ke server WebSocket lainnya, sekaligus mendistribusikan *event* pembuatan data baru.
5.  **Search & Indexing Service (Elasticsearch):** Servis independen yang membaca aliran data dari Message Broker (misal: saat *user* baru mendaftar atau pesan baru dikirim), lalu mengindeksnya agar pencarian jutaan baris teks berjalan dalam hitungan milidetik.
6.  **Push Notification Service:** Worker di latar belakang yang menembak API Firebase Cloud Messaging (FCM) / APNs untuk mengirim notifikasi ke pengguna yang sedang *offline*.


## Paradigma Arsitektur: Event Sourcing & CQRS + Idempotensi
Untuk menjamin tidak ada data yang hilang (*Data Guarantee*) dan mencegah duplikasi, sistem ini menganut pola rancang bangun tingkat lanjut:

1. **Idempotency Gatekeeper:** Setiap *request* yang masuk melalui REST API wajib membawa Kunci Idempotensi. Redis bertugas mengunci (*Lock*) kunci ini. Jika *request* yang sama datang dua kali akibat *retry* dari *Frontend* yang *lag*, sistem otomatis menolaknya di pintu depan.
2. **Command (REST API):** API bertugas murni sebagai *Event Publisher*. Ia menerima *request*, memvalidasinya, lalu meneriakkan *event* (misal: `MessageCreated`) ke Apache Kafka, lalu langsung memberikan respons `202 Accepted` kepada klien.
3. **Source of Truth (Kafka):** Apache Kafka berfungsi sebagai buku besar catatan sejarah (*Log Append-Only*). Kafka adalah pilar utama penyimpan kebenaran mutlak data.
4. **Query & Projector (Worker & MySQL):** Proses penyimpanan ke *database* relasional dilakukan secara asinkronus oleh *Worker* (Goroutine) di latar belakang. MySQL hanya bertindak sebagai *Read Model* (tampilan akhir) agar data mudah di-`GET` oleh klien.