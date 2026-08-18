package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
	"github.com/Raflirr70/ToDoList.git/internal/usecase"
)

// MockTodoListRepository adalah mock implementasi untuk domain.TodoListRepository
type MockTodoListRepository struct {
	todos  map[int64]domain.TodoItem
	nextID int64
}

func NewMockTodoListRepository() *MockTodoListRepository {
	return &MockTodoListRepository{
		todos:  make(map[int64]domain.TodoItem),
		nextID: 1,
	}
}

func (m *MockTodoListRepository) Create(todo *domain.TodoItem) (*domain.TodoItem, error) {
	todo.ListID = m.nextID
	todo.CreatedAt = time.Now()
	todo.UpdatedAt = time.Now()
	if todo.Status == "" {
		todo.Status = "pending"
	}
	m.todos[todo.ListID] = *todo
	m.nextID++
	return todo, nil
}

func (m *MockTodoListRepository) FindAll(userID int64) ([]domain.TodoItem, error) {
	list := make([]domain.TodoItem, 0, len(m.todos))
	for _, item := range m.todos {
		if userID > 0 && item.UserID != userID {
			continue
		}
		list = append(list, item)
	}
	return list, nil
}

func (m *MockTodoListRepository) FindByID(listID int64) (*domain.TodoItem, error) {
	item, ok := m.todos[listID]
	if !ok {
		return nil, errors.New("data todo tidak ditemukan")
	}
	return &item, nil
}

func (m *MockTodoListRepository) Update(todo *domain.TodoItem) (*domain.TodoItem, error) {
	_, ok := m.todos[todo.ListID]
	if !ok {
		return nil, errors.New("data todo tidak ditemukan")
	}
	todo.UpdatedAt = time.Now()
	m.todos[todo.ListID] = *todo
	return todo, nil
}

func (m *MockTodoListRepository) ToggleStatus(listID int64) (*domain.TodoItem, error) {
	item, ok := m.todos[listID]
	if !ok {
		return nil, errors.New("data todo tidak ditemukan")
	}
	if item.Status == "completed" {
		item.Status = "pending"
	} else {
		item.Status = "completed"
	}
	item.UpdatedAt = time.Now()
	m.todos[listID] = item
	return &item, nil
}

func (m *MockTodoListRepository) Delete(listID int64) error {
	_, ok := m.todos[listID]
	if !ok {
		return errors.New("data todo tidak ditemukan")
	}
	delete(m.todos, listID)
	return nil
}

// ==================== TEST CASES ====================

func TestTodoListUsecase_Create(t *testing.T) {
	mockTodoRepo := NewMockTodoListRepository()
	mockUserRepo := NewMockUserRepository()
	uc := usecase.NewTodoListUsecase(mockTodoRepo, mockUserRepo)

	t.Run("Sukses Membuat Todo", func(t *testing.T) {
		req := &domain.CreateTodoListRequest{
			ListName:    "Belajar Unit Testing Go",
			Description: "Membuat mock repository dan assert test",
			UserID:      1,
		}

		res, err := uc.Create(req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, int64(1), res.ListID)
		assert.Equal(t, "Belajar Unit Testing Go", res.ListName)
		assert.Equal(t, "pending", res.Status)
	})

	t.Run("Gagal Jika Nama Tugas Kosong", func(t *testing.T) {
		req := &domain.CreateTodoListRequest{
			ListName: "   ",
		}

		res, err := uc.Create(req)

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "tidak boleh kosong")
	})

	t.Run("Otomatis Menggunakan Default User jika UserID <= 0", func(t *testing.T) {
		req := &domain.CreateTodoListRequest{
			ListName: "Tugas Tanpa User ID",
			UserID:   0,
		}

		res, err := uc.Create(req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.True(t, res.UserID > 0)
	})
}

func TestTodoListUsecase_ToggleStatus(t *testing.T) {
	mockTodoRepo := NewMockTodoListRepository()
	mockUserRepo := NewMockUserRepository()
	uc := usecase.NewTodoListUsecase(mockTodoRepo, mockUserRepo)

	created, _ := uc.Create(&domain.CreateTodoListRequest{
		ListName: "Tugas A",
		UserID:   1,
	})

	t.Run("Sukses Toggle dari Pending ke Completed", func(t *testing.T) {
		res, err := uc.ToggleStatus(created.ListID)
		assert.NoError(t, err)
		assert.Equal(t, "completed", res.Status)
	})

	t.Run("Sukses Toggle kembali dari Completed ke Pending", func(t *testing.T) {
		res, err := uc.ToggleStatus(created.ListID)
		assert.NoError(t, err)
		assert.Equal(t, "pending", res.Status)
	})

	t.Run("Gagal Toggle jika ID tidak valid", func(t *testing.T) {
		res, err := uc.ToggleStatus(0)
		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func TestTodoListUsecase_Update(t *testing.T) {
	mockTodoRepo := NewMockTodoListRepository()
	mockUserRepo := NewMockUserRepository()
	uc := usecase.NewTodoListUsecase(mockTodoRepo, mockUserRepo)

	created, _ := uc.Create(&domain.CreateTodoListRequest{
		ListName:    "Judul Lama",
		Description: "Deskripsi Lama",
		UserID:      1,
	})

	t.Run("Sukses Update Judul & Deskripsi", func(t *testing.T) {
		res, err := uc.Update(created.ListID, &domain.UpdateTodoListRequest{
			ListName:    "Judul Baru",
			Description: "Deskripsi Baru",
			Status:      "completed",
		})

		assert.NoError(t, err)
		assert.Equal(t, "Judul Baru", res.ListName)
		assert.Equal(t, "Deskripsi Baru", res.Description)
		assert.Equal(t, "completed", res.Status)
	})
}

func TestTodoListUsecase_Delete(t *testing.T) {
	mockTodoRepo := NewMockTodoListRepository()
	mockUserRepo := NewMockUserRepository()
	uc := usecase.NewTodoListUsecase(mockTodoRepo, mockUserRepo)

	created, _ := uc.Create(&domain.CreateTodoListRequest{
		ListName: "Tugas Mau Dihapus",
		UserID:   1,
	})

	t.Run("Sukses Delete Todo", func(t *testing.T) {
		err := uc.Delete(created.ListID)
		assert.NoError(t, err)

		// Verifikasi sudah terhapus
		_, errFind := uc.GetByID(created.ListID)
		assert.Error(t, errFind)
	})

	t.Run("Gagal Delete ID tidak valid", func(t *testing.T) {
		err := uc.Delete(-1)
		assert.Error(t, err)
	})
}
