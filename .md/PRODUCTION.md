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