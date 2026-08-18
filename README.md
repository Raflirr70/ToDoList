# 🏗️ Panduan & Template Struktur Folder Clean Architecture (Golang + Gin)

Template boilerplate **Clean Architecture** menggunakan **Golang**, framework **Gin**, dan database **PostgreSQL**.
Dilengkapi dengan sistem **Database Migration (UP / DOWN)** yang bisa dijalankan langsung lewat terminal.

---

## 🍽️ Analogi Sederhana Clean Architecture (Seperti Restoran)

Untuk memudahkan pemahaman alur kerja Clean Architecture, bayangkan aplikasi Anda seperti sebuah **Restoran**:

| Komponen Clean Architecture | Analogi di Restoran | Tugas & Tanggung Jawab |
| :--- | :--- | :--- |
| **`Client / User`** | **Pelanggan** | Datang dan memesan makanan (mengirim HTTP Request via Postman/Web/Mobile). |
| **`delivery/http/handler`** | **Pelayan (Waiter)** | Menerima pesanan pelanggan, memeriksa format pesanan, lalu menyerahkan nota pesanan ke Koki. Saat pesanan selesai, pelayan menyajikannya kembali ke pelanggan dalam bentuk HTTP Response (JSON). |
| **`usecase / service`** | **Koki / Chef (Otak Bisnis)** | Memasak pesanan sesuai resep & aturan bisnis (misal: validasi data, kalkulasi harga). Koki tidak melayani pelanggan langsung dan tidak mengambil bahan ke pasar sendiri. |
| **`domain`** | **Buku Menu & Standar SOP** | Kontrak standar yang menentukan bentuk data (Entity) serta daftar fungsi interface yang wajib dibuat oleh Koki dan Petugas Gudang. |
| **`repository`** | **Petugas Gudang Bahan** | Mengambilkan dan menyimpan bahan baku dari rak/lemari es (Database) saat diminta oleh Koki. |
| **`Database PostgreSQL`** | **Lemari Es / Rak Gudang** | Tempat fisik penyimpanan data relasional. |

---

## 📂 Struktur Folder Proyek

```text
ToDoList/
├── cmd/
│   ├── api/
│   │   └── main.go              # Entry point aplikasi Web API Gin
│   └── migrate/
│       └── main.go              # CLI Runner untuk Database Migration (UP/DOWN)
├── internal/
│   ├── config/
│   │   └── config.go            # Pengelola konfigurasi (.env, port, kredensial PostgreSQL)
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/
│   │       │   └── handler.go       # HTTP Controller (Menerima Request HTTP & Mengembalikan Response)
│   │       ├── middleware/
│   │       │   └── logger.go        # Middleware Gin (Logger, CORS, Auth JWT)
│   │       └── route.go             # Pendaftaran routing URL endpoint Gin
│   ├── domain/
│   │   └── entity.go            # Entity (Struct Data Murni) & Interface Kontrak
│   ├── repository/
│   │   └── repository.go        # Akses Database (Query SQL / PostgreSQL)
│   └── usecase/
│       └── usecase.go           # Logika Bisnis / Business Rules
├── migrations/
│   ├── 000001_create_users_table.up.sql       # Migrasi UP: Tabel users
│   ├── 000001_create_users_table.down.sql     # Migrasi DOWN: Hapus tabel users
│   ├── 000002_create_todolist_table.up.sql    # Migrasi UP: Tabel todolist
│   └── 000002_create_todolist_table.down.sql  # Migrasi DOWN: Hapus tabel todolist
├── pkg/
│   └── response/
│       └── response.go          # Helper umum standarisasi format response JSON
├── .env.example                 # Contoh variabel environment PostgreSQL
├── go.mod                       # Modul Go & dependensi
├── main.go                      # Runner alternatif di root
└── README.md                    # Dokumentasi panduan ini
```

---

## 🗄️ Skema Database & Migrasi (PostgreSQL)

Proyek ini telah menyediakan file migrasi DDL untuk tabel `users` dan `todolist`:

### 1. Tabel `users`
* `userid` (BIGSERIAL PRIMARY KEY)
* `email` (VARCHAR UNIQUE NOT NULL)
* `password` (VARCHAR NOT NULL)
* `name` (VARCHAR NOT NULL)
* `created_at` (TIMESTAMP WITH TIME ZONE)
* `updated_at` (TIMESTAMP WITH TIME ZONE)

### 2. Tabel `todolist`
* `listid` (BIGSERIAL PRIMARY KEY)
* `listname` (VARCHAR NOT NULL)
* `description` (TEXT)
* `status` (VARCHAR DEFAULT 'pending')
* `created_at` (TIMESTAMP WITH TIME ZONE)
* `updated_at` (TIMESTAMP WITH TIME ZONE)
* `userid` (BIGINT NOT NULL, FOREIGN KEY ke `users(userid)` ON DELETE CASCADE)

---

## ⚡ Perintah Terminal untuk Menjalankan Migrasi

Pastikan database PostgreSQL Anda sudah dibuat (contoh: `todolist_db`) dan konfigurasi di `.env` sudah sesuai.

### 1. Menjalankan Semua Migrasi UP (Buat Tabel)
```bash
go run cmd/migrate/main.go up
```

### 2. Menjalankan Migrasi DOWN (Rollback / Hapus Semua Tabel)
```bash
go run cmd/migrate/main.go down
```

### 3. Migrasi STEP (Maju / Mundur 1 Langkah)
* **Maju 1 file migrasi UP**:
  ```bash
  go run cmd/migrate/main.go step 1
  ```
* **Mundur 1 file migrasi DOWN**:
  ```bash
  go run cmd/migrate/main.go step -1
  ```

### 4. Cek Versi Migrasi Aktif
```bash
go run cmd/migrate/main.go version
```

### 5. Force Version (Jika terjadi status dirty/error)
```bash
go run cmd/migrate/main.go force 1
```

---

## 🏃 Cara Menjalankan Server Web API

1. **Jalankan Aplikasi**:
   ```bash
   go run main.go
   ```
   *atau:*
   ```bash
   go run cmd/api/main.go
   ```

2. **Cek Server Berjalan**:
   Buka browser atau Postman: `GET http://localhost:8080/ping`
