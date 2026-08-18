package domain

import "time"

/*
================================================================================
📌 FUNGSI FOLDER: internal/domain/
================================================================================
Folder ini adalah "JANTUNG" dari Clean Architecture.

FUNGSI UTAMA:
1. Menyimpan "Entity / Model" (Struct data murni bisnis Anda).
2. Menyimpan "Interface / Kontrak" yang menentukan fungsi apa saja yang harus
   dibuat oleh layer Repository (database) dan layer Usecase (logika bisnis).

ATURAN PENTING:
- Layer ini adalah layer paling independen.
- TIDAK BOLEH meng-import (bergantung pada) layer luar seperti:
  handler, repository, database, framework Gin, dsb.

================================================================================
💡 CONTOH CARA PENGGUNAAN DI FOLDER INI:
================================================================================
1. Buat struct entitas data bisnis Anda (misal: User, Product, Order, dsb).
2. Tentukan interface Repository (apa saja operasi database yang dibutuhkan).
3. Tentukan interface Usecase (apa saja aksi bisnis yang bisa dilakukan).
*/

// ExampleEntity adalah contoh struct entitas domain kosongan.
// Ganti / tambahkan struct ini sesuai kebutuhan fitur aplikasi Anda (contoh: User, Product, dll).
type ExampleEntity struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ExampleRequestDTO adalah contoh struct format data input dari client/user.
type ExampleRequestDTO struct {
	Name string `json:"name" binding:"required"`
}

// ExampleRepository adalah INTERFACE (KONTRAK) untuk layer database.
// Layer usecase hanya perlu tahu interface ini tanpa peduli database-nya MySQL/Postgres/Mongo.
type ExampleRepository interface {
	Create(entity *ExampleEntity) (*ExampleEntity, error)
	FindByID(id int64) (*ExampleEntity, error)
	FindAll() ([]ExampleEntity, error)
	Update(entity *ExampleEntity) (*ExampleEntity, error)
	Delete(id int64) error
}

// ExampleUsecase adalah INTERFACE (KONTRAK) untuk layer logika bisnis.
// Layer handler hanya perlu memanggil interface ini.
type ExampleUsecase interface {
	Create(req *ExampleRequestDTO) (*ExampleEntity, error)
	GetByID(id int64) (*ExampleEntity, error)
	GetAll() ([]ExampleEntity, error)
	Delete(id int64) error
}
