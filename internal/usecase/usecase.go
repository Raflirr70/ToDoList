package usecase

import (
	"errors"
	"strings"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

/*
================================================================================
📌 FUNGSI FOLDER: internal/usecase/ (atau service/)
================================================================================
Folder ini adalah "OTAK" atau PUSAT LOGIKA BISNIS aplikasi.

FUNGSI UTAMA:
1. Menjalankan alur proses bisnis (Business Flow & Business Rules).
2. Melakukan validasi logika bisnis (misal: "Nama tidak boleh kosong", "Email sudah terdaftar", dsb).
3. Mengimplementasikan interface Usecase yang ada di folder `internal/domain/`.
4. Memanggil interface Repository untuk menyimpan atau mengambil data.

ATURAN PENTING:
- Layer ini TIDAK peduli dari mana request datang (bisa dari HTTP REST API, gRPC, CLI, dsb).
- Layer ini TIDAK BOLEH memanggil query database langsung, wajib lewat Interface Repository.

================================================================================
💡 CONTOH CARA PENGGUNAAN DI FOLDER INI:
================================================================================
1. Buat struct usecase yang menampung interface repository (Dependency Injection).
2. Buat fungsi constructor `New...Usecase(repo domain.ExampleRepository)`.
3. Tulis aturan logika bisnis di tiap method sebelum memanggil fungsi repository.
*/

type exampleUsecase struct {
	repo domain.ExampleRepository
}

// NewExampleUsecase membuat instance baru dari ExampleUsecase dengan menyuntikkan (inject) repository.
func NewExampleUsecase(repo domain.ExampleRepository) domain.ExampleUsecase {
	return &exampleUsecase{
		repo: repo,
	}
}

func (u *exampleUsecase) Create(req *domain.ExampleRequestDTO) (*domain.ExampleEntity, error) {
	// Contoh Logika Bisnis: Validasi nama tidak boleh kosong
	cleanName := strings.TrimSpace(req.Name)
	if cleanName == "" {
		return nil, errors.New("nama tidak boleh kosong")
	}

	newEntity := &domain.ExampleEntity{
		Name: cleanName,
	}

	// Panggil repository untuk menyimpan data
	return u.repo.Create(newEntity)
}

func (u *exampleUsecase) GetByID(id int64) (*domain.ExampleEntity, error) {
	if id <= 0 {
		return nil, errors.New("ID tidak valid")
	}
	return u.repo.FindByID(id)
}

func (u *exampleUsecase) GetAll() ([]domain.ExampleEntity, error) {
	return u.repo.FindAll()
}

func (u *exampleUsecase) Delete(id int64) error {
	if id <= 0 {
		return errors.New("ID tidak valid")
	}
	return u.repo.Delete(id)
}
