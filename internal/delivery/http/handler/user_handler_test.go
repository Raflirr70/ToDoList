package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/Raflirr70/ToDoList.git/internal/delivery/http/handler"
	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

type MockUserUsecase struct{}

func (m *MockUserUsecase) Register(req *domain.CreateUserRequest) (*domain.User, error) {
	if req.Email == "duplicate@example.com" {
		return nil, errors.New("email sudah terdaftar")
	}
	return &domain.User{
		UserID: 1,
		Email:  req.Email,
		Name:   req.Name,
	}, nil
}

func (m *MockUserUsecase) GetByID(id int64) (*domain.User, error) {
	if id == 1 {
		return &domain.User{UserID: 1, Email: "user@example.com", Name: "User 1"}, nil
	}
	return nil, errors.New("user tidak ditemukan")
}

func (m *MockUserUsecase) GetAll() ([]domain.User, error) {
	return []domain.User{
		{UserID: 1, Email: "user1@example.com", Name: "User 1"},
	}, nil
}

func (m *MockUserUsecase) GetDefaultUser() (*domain.User, error) {
	return &domain.User{UserID: 1, Email: "default@todolist.local", Name: "Default User"}, nil
}

func setupUserRouter(userHandler *handler.UserHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/users/register", userHandler.Register)
	r.GET("/api/v1/users", userHandler.GetAll)
	r.GET("/api/v1/users/default", userHandler.GetDefault)
	r.GET("/api/v1/users/:id", userHandler.GetByID)
	return r
}

func TestUserHandler_Register(t *testing.T) {
	mockUC := &MockUserUsecase{}
	h := handler.NewUserHandler(mockUC)
	r := setupUserRouter(h)

	t.Run("Status 201 Created saat valid", func(t *testing.T) {
		body := map[string]interface{}{
			"email":    "user@example.com",
			"password": "password123",
			"name":     "User Baru",
		}
		jsonBytes, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/users/register", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "User berhasil didaftarkan")
	})

	t.Run("Status 400 Bad Request saat email duplicate", func(t *testing.T) {
		body := map[string]interface{}{
			"email":    "duplicate@example.com",
			"password": "password123",
			"name":     "User Duplicate",
		}
		jsonBytes, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/users/register", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "email sudah terdaftar")
	})
}

func TestUserHandler_GetDefault(t *testing.T) {
	mockUC := &MockUserUsecase{}
	h := handler.NewUserHandler(mockUC)
	r := setupUserRouter(h)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/users/default", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Default User")
}
