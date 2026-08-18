package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
	"github.com/Raflirr70/ToDoList.git/pkg/response"
)

type UserHandler struct {
	userUsecase domain.UserUsecase
}

func NewUserHandler(usecase domain.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: usecase}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req domain.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("Format input data tidak valid", err.Error()))
		return
	}

	res, err := h.userUsecase.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusCreated, response.SuccessResponse("User berhasil didaftarkan", res))
}

func (h *UserHandler) GetAll(c *gin.Context) {
	res, err := h.userUsecase.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse("Gagal memuat daftar user", err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil memuat daftar user", res))
}

func (h *UserHandler) GetDefault(c *gin.Context) {
	res, err := h.userUsecase.GetDefaultUser()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse("Gagal memuat default user", err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil memuat default user", res))
}

func (h *UserHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID tidak valid", nil))
		return
	}

	res, err := h.userUsecase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse(err.Error(), nil))
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil memuat detail user", res))
}
