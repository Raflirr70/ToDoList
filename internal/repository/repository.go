package repository

import (
	"errors"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

/*
================================================================================
📌 FUNGSI FOLDER: internal/repository/
================================================================================
Folder ini bertugas khusus mengurus AKSES DATA (Database / External Storage).

FUNGSI UTAMA:
1. Tempat menulis query database (SQL murni, GORM, PostgreSQL, MongoDB, Redis, dsb).
2. Mengimplementasikan interface Repository yang ada di folder `internal/domain/`.
3. Menerima instruksi dari Usecase untuk: Create, Read, Update, Delete (CRUD) data.

ATURAN PENTING:
- TIDAK BOLEH ada Logika Bisnis di sini (logika bisnis tempatnya di Usecase).
- Murni hanya urusan simpan/ambil data ke/dari database.

================================================================================
💡 CONTOH CARA PENGGUNAAN DI FOLDER INI:
================================================================================
1. Buat struct repository yang menampung koneksi DB (misal `*gorm.DB` atau `*sql.DB`).
2. Buat fungsi constructor `New...Repository(...)`.
3. Implementasikan semua method interface yang sudah didefinisikan di `domain`.
*/

type exampleRepository struct {
	// Masukkan koneksi database Anda di sini jika sudah ada, contoh:
	// db *gorm.DB
	// db *sql.DB
}

// NewExampleRepository membuat instance baru dari ExampleRepository.
func NewExampleRepository() domain.ExampleRepository {
	return &exampleRepository{}
}

func (r *exampleRepository) Create(entity *domain.ExampleEntity) (*domain.ExampleEntity, error) {
	// Contoh: r.db.Create(entity).Error
	return entity, nil
}

func (r *exampleRepository) FindByID(id int64) (*domain.ExampleEntity, error) {
	// Contoh: r.db.First(&entity, id).Error
	if id <= 0 {
		return nil, errors.New("data tidak ditemukan")
	}
	return &domain.ExampleEntity{ID: id, Name: "Contoh Data"}, nil
}

func (r *exampleRepository) FindAll() ([]domain.ExampleEntity, error) {
	// Contoh: r.db.Find(&list).Error
	return []domain.ExampleEntity{}, nil
}

func (r *exampleRepository) Update(entity *domain.ExampleEntity) (*domain.ExampleEntity, error) {
	// Contoh: r.db.Save(entity).Error
	return entity, nil
}

func (r *exampleRepository) Delete(id int64) error {
	// Contoh: r.db.Delete(&domain.ExampleEntity{}, id).Error
	return nil
}
