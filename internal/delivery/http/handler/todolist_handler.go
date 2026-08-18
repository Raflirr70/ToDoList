package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
	"github.com/Raflirr70/ToDoList.git/pkg/response"
)

type TodoListHandler struct {
	todoUsecase domain.TodoListUsecase
}

func NewTodoListHandler(usecase domain.TodoListUsecase) *TodoListHandler {
	return &TodoListHandler{todoUsecase: usecase}
}

// Create menangani POST /api/v1/todos
func (h *TodoListHandler) Create(c *gin.Context) {
	var req domain.CreateTodoListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("Format input tidak valid atau listname kosong", err.Error()))
		return
	}

	result, err := h.todoUsecase.Create(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusCreated, response.SuccessResponse("Tugas berhasil ditambahkan", result))
}

// GetAll menangani GET /api/v1/todos
func (h *TodoListHandler) GetAll(c *gin.Context) {
	userIDStr := c.Query("userid")
	var userID int64
	if userIDStr != "" {
		userID, _ = strconv.ParseInt(userIDStr, 10, 64)
	}

	results, err := h.todoUsecase.GetAll(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse("Gagal memuat daftar tugas", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil memuat daftar tugas", results))
}

// GetByID menangani GET /api/v1/todos/:id
func (h *TodoListHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID tidak valid", nil))
		return
	}

	result, err := h.todoUsecase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil memuat detail tugas", result))
}

// Update menangani PUT /api/v1/todos/:id
func (h *TodoListHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID tidak valid", nil))
		return
	}

	var req domain.UpdateTodoListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("Format input tidak valid", err.Error()))
		return
	}

	result, err := h.todoUsecase.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Tugas berhasil diperbarui", result))
}

// ToggleStatus menangani PATCH /api/v1/todos/:id/toggle
func (h *TodoListHandler) ToggleStatus(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID tidak valid", nil))
		return
	}

	result, err := h.todoUsecase.ToggleStatus(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Status tugas berhasil diubah", result))
}

// Delete menangani DELETE /api/v1/todos/:id
func (h *TodoListHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID tidak valid", nil))
		return
	}

	if err := h.todoUsecase.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Tugas berhasil dihapus", nil))
}
