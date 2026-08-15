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