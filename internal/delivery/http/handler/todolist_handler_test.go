package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/Raflirr70/ToDoList.git/internal/delivery/http/handler"
	"github.com/Raflirr70/ToDoList.git/internal/domain"
)

// MockTodoListUsecase untuk testing handler
type MockTodoListUsecase struct {
	todos []domain.TodoItem
}

func (m *MockTodoListUsecase) Create(req *domain.CreateTodoListRequest) (*domain.TodoItem, error) {
	if req.ListName == "" {
		return nil, errors.New("nama tugas tidak boleh kosong")
	}
	item := &domain.TodoItem{
		ListID:      1,
		ListName:    req.ListName,
		Description: req.Description,
		Status:      "pending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		UserID:      req.UserID,
	}
	return item, nil
}

func (m *MockTodoListUsecase) GetAll(userID int64) ([]domain.TodoItem, error) {
	return []domain.TodoItem{
		{ListID: 1, ListName: "Tugas 1", Status: "pending"},
		{ListID: 2, ListName: "Tugas 2", Status: "completed"},
	}, nil
}

func (m *MockTodoListUsecase) GetByID(listID int64) (*domain.TodoItem, error) {
	if listID == 1 {
		return &domain.TodoItem{ListID: 1, ListName: "Tugas 1", Status: "pending"}, nil
	}
	return nil, errors.New("data todo tidak ditemukan")
}

func (m *MockTodoListUsecase) Update(listID int64, req *domain.UpdateTodoListRequest) (*domain.TodoItem, error) {
	if listID == 1 {
		return &domain.TodoItem{ListID: 1, ListName: req.ListName, Status: req.Status}, nil
	}
	return nil, errors.New("data todo tidak ditemukan")
}

func (m *MockTodoListUsecase) ToggleStatus(listID int64) (*domain.TodoItem, error) {
	if listID == 1 {
		return &domain.TodoItem{ListID: 1, ListName: "Tugas 1", Status: "completed"}, nil
	}
	return nil, errors.New("data todo tidak ditemukan")
}

func (m *MockTodoListUsecase) Delete(listID int64) error {
	if listID == 1 {
		return nil
	}
	return errors.New("data todo tidak ditemukan")
}

// ==================== TEST CASES ====================

func setupRouter(todoHandler *handler.TodoListHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/todos", todoHandler.Create)
	r.GET("/api/v1/todos", todoHandler.GetAll)
	r.GET("/api/v1/todos/:id", todoHandler.GetByID)
	r.PATCH("/api/v1/todos/:id/toggle", todoHandler.ToggleStatus)
	r.DELETE("/api/v1/todos/:id", todoHandler.Delete)
	return r
}

func TestTodoListHandler_Create(t *testing.T) {
	mockUC := &MockTodoListUsecase{}
	h := handler.NewTodoListHandler(mockUC)
	r := setupRouter(h)

	t.Run("Status 201 Created saat input valid", func(t *testing.T) {
		body := map[string]interface{}{
			"listname":    "Mengerjakan PR Go",
			"description": "Clean Architecture testing",
			"userid":      1,
		}
		jsonBytes, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/todos", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "Tugas berhasil ditambahkan")
	})

	t.Run("Status 400 Bad Request saat listname kosong", func(t *testing.T) {
		body := map[string]interface{}{
			"description": "Tanpa listname",
		}
		jsonBytes, _ := json.Marshal(body)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/todos", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestTodoListHandler_GetAll(t *testing.T) {
	mockUC := &MockTodoListUsecase{}
	h := handler.NewTodoListHandler(mockUC)
	r := setupRouter(h)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/todos", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Tugas 1")
	assert.Contains(t, w.Body.String(), "Tugas 2")
}

func TestTodoListHandler_ToggleStatus(t *testing.T) {
	mockUC := &MockTodoListUsecase{}
	h := handler.NewTodoListHandler(mockUC)
	r := setupRouter(h)

	t.Run("Status 200 OK saat toggle valid", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/todos/1/toggle", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "completed")
	})

	t.Run("Status 400 Bad Request saat ID bukan angka", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/todos/abc/toggle", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
