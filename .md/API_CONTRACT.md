# API Contract

## 1. REST API: Membuat Grup Obrolan
Dikelola oleh **Core Chat Service**.

*   **Endpoint:** `POST /api/v1/groups`
*   **Request Payload:**
    \`\`\`json
    {
      "name": "Grup Belajar Golang",
      "participant_ids": [1, 2]
    }
    \`\`\`
*   **Response Payload:**
    \`\`\`json
    {
      "status": "success",
      "message": "Ruangan obrolan berhasil dibentuk",
      "data": {
        "group_id": 8,
        "name": "Grup Belajar Golang",
        "created_at": "2026-08-02T17:05:00Z"
      }
    }
    \`\`\`

## 2. WebSocket: Mengirim Pesan Real-time
Dikelola oleh **WebSocket Gateway Service**.
Catatan: Identitas pengirim (`user_id`) didapatkan dari Token JWT saat proses handshake, tidak dikirim melalui payload.

*   **Request Payload (Dari Klien):**
    \`\`\`json
    {
      "action": "send_message",
      "payload": {
        "group_id": 8,
        "body": "Halo semua!"
      }
    }
    \`\`\`