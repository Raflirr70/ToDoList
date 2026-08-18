package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Raflirr70/ToDoList.git/internal/domain"
	"github.com/Raflirr70/ToDoList.git/pkg/response"
)

/*
================================================================================
📌 FUNGSI FOLDER: internal/delivery/http/handler/ (atau controller/)
================================================================================
Folder ini adalah "PINTU DEPAN / PELAYAN" yang berhadapan langsung dengan client HTTP.

FUNGSI UTAMA:
1. Menerima HTTP Request (JSON Body, Path Param, Query Param, Header).
2. Memvalidasi format request (binding JSON ke Struct).
3. Memanggil Usecase untuk mengeksekusi logika bisnis.
4. Mengembalikan HTTP Response berupa JSON & Status Code (200, 201, 400, 404, 500).

ATURAN PENTING:
- TIDAK BOLEH menulis query database langsung di sini!
- TIDAK BOLEH menulis logika bisnis rumit di sini (serahkan ke Usecase).

================================================================================
💡 CONTOH CARA PENGGUNAAN DI FOLDER INI:
================================================================================
1. Buat struct Handler yang menampung interface Usecase.
2. Buat fungsi constructor `New...Handler(usecase domain.ExampleUsecase)`.
3. Buat method handler dengan parameter `c *gin.Context`.
*/

type ExampleHandler struct {
	usecase domain.ExampleUsecase
}

// NewExampleHandler membuat instance baru dari ExampleHandler.
func NewExampleHandler(usecase domain.ExampleUsecase) *ExampleHandler {
	return &ExampleHandler{
		usecase: usecase,
	}
}

// Create menangani endpoint POST
func (h *ExampleHandler) Create(c *gin.Context) {
	var req domain.ExampleRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("Format request tidak valid", err.Error()))
		return
	}

	result, err := h.usecase.Create(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusCreated, response.SuccessResponse("Data berhasil dibuat", result))
}

// GetAll menangani endpoint GET (mengambil semua list)
func (h *ExampleHandler) GetAll(c *gin.Context) {
	results, err := h.usecase.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse("Gagal mengambil data", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil mengambil data", results))
}

// GetByID menangani endpoint GET /:id (mengambil detail berdasarkan ID)
func (h *ExampleHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID harus berupa angka", nil))
		return
	}

	result, err := h.usecase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Berhasil mengambil detail", result))
}

// Delete menangani endpoint DELETE /:id
func (h *ExampleHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse("ID harus berupa angka", nil))
		return
	}

	if err := h.usecase.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse("Data berhasil dihapus", nil))
}
