package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
	"github.com/Raflirr70/ToDoList.git/internal/usecase"
)

// MockUserRepository adalah mock implementasi untuk domain.UserRepository
type MockUserRepository struct {
	users        map[int64]domain.User
	emailIndex   map[string]int64
	nextID       int64
	shouldFail   bool
	errorMessage string
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:      make(map[int64]domain.User),
		emailIndex: make(map[string]int64),
		nextID:     1,
	}
}

func (m *MockUserRepository) Create(user *domain.User) (*domain.User, error) {
	if m.shouldFail {
		return nil, errors.New(m.errorMessage)
	}
	user.UserID = m.nextID
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	m.users[user.UserID] = *user
	m.emailIndex[user.Email] = user.UserID
	m.nextID++
	return user, nil
}

func (m *MockUserRepository) FindByID(id int64) (*domain.User, error) {
	if m.shouldFail {
		return nil, errors.New(m.errorMessage)
	}
	u, ok := m.users[id]
	if !ok {
		return nil, errors.New("user tidak ditemukan")
	}
	return &u, nil
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	if m.shouldFail {
		return nil, errors.New(m.errorMessage)
	}
	id, ok := m.emailIndex[email]
	if !ok {
		return nil, errors.New("user tidak ditemukan")
	}
	u := m.users[id]
	return &u, nil
}

func (m *MockUserRepository) FindAll() ([]domain.User, error) {
	if m.shouldFail {
		return nil, errors.New(m.errorMessage)
	}
	list := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		list = append(list, u)
	}
	return list, nil
}

func (m *MockUserRepository) EnsureDefaultUser() (*domain.User, error) {
	if len(m.users) > 0 {
		for _, u := range m.users {
			return &u, nil
		}
	}
	return m.Create(&domain.User{
		Email: "default@todolist.local",
		Name:  "Default User",
	})
}

// ==================== TEST CASES ====================

func TestUserUsecase_Register(t *testing.T) {
	t.Run("Sukses Mendaftarkan User", func(t *testing.T) {
		mockRepo := NewMockUserRepository()
		uc := usecase.NewUserUsecase(mockRepo)

		req := &domain.CreateUserRequest{
			Email:    "test@example.com",
			Password: "secretpassword",
			Name:     "Test User",
		}

		res, err := uc.Register(req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, int64(1), res.UserID)
		assert.Equal(t, "test@example.com", res.Email)
		assert.Equal(t, "Test User", res.Name)
	})

	t.Run("Gagal jika Email/Nama Kosong", func(t *testing.T) {
		mockRepo := NewMockUserRepository()
		uc := usecase.NewUserUsecase(mockRepo)

		req := &domain.CreateUserRequest{
			Email:    "",
			Password: "123",
			Name:     "",
		}

		res, err := uc.Register(req)

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "tidak boleh kosong")
	})

	t.Run("Gagal jika Email Sudah Terdaftar", func(t *testing.T) {
		mockRepo := NewMockUserRepository()
		uc := usecase.NewUserUsecase(mockRepo)

		req := &domain.CreateUserRequest{
			Email:    "duplicate@example.com",
			Password: "secretpassword",
			Name:     "User Pertama",
		}

		_, _ = uc.Register(req)
		res2, err2 := uc.Register(req)

		assert.Error(t, err2)
		assert.Nil(t, res2)
		assert.Contains(t, err2.Error(), "email sudah terdaftar")
	})
}

func TestUserUsecase_GetByID(t *testing.T) {
	mockRepo := NewMockUserRepository()
	uc := usecase.NewUserUsecase(mockRepo)

	created, _ := uc.Register(&domain.CreateUserRequest{
		Email:    "user@example.com",
		Password: "pass",
		Name:     "Budi",
	})

	t.Run("Sukses GetByID", func(t *testing.T) {
		res, err := uc.GetByID(created.UserID)
		assert.NoError(t, err)
		assert.Equal(t, "Budi", res.Name)
	})

	t.Run("Gagal ID tidak valid (<= 0)", func(t *testing.T) {
		res, err := uc.GetByID(0)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "ID user tidak valid")
	})
}
