# Arsitektur Sistem (Microservices)

Sistem ini dipecah menjadi beberapa komponen independen yang saling berkomunikasi:

1.  **API Gateway:** Titik masuk utama untuk semua request HTTP dari klien.
2.  **WebSocket Gateway Service:** Dibangun dengan Golang murni. Bertugas menahan koneksi TCP/WebSocket yang terbuka agar klien terus terhubung tanpa membebani RAM secara berlebihan.
3.  **Core Chat Service:** Mengelola logika bisnis utama (membuat grup, validasi, dan penyimpanan ke MySQL).
4.  **Message Broker:** Jembatan komunikasi antar-servis agar pesan dari satu server WebSocket bisa disiarkan ke server WebSocket lainnya, sekaligus mendistribusikan *event* pembuatan data baru.
5.  **Search & Indexing Service (Elasticsearch):** Servis independen yang membaca aliran data dari Message Broker (misal: saat *user* baru mendaftar atau pesan baru dikirim), lalu mengindeksnya agar pencarian jutaan baris teks berjalan dalam hitungan milidetik.
6.  **Push Notification Service:** Worker di latar belakang yang menembak API Firebase Cloud Messaging (FCM) / APNs untuk mengirim notifikasi ke pengguna yang sedang *offline*.