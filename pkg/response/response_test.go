package response_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Raflirr70/ToDoList.git/pkg/response"
)

func TestSuccessResponse(t *testing.T) {
	data := map[string]string{"foo": "bar"}
	res := response.SuccessResponse("Berhasil memuat data", data)

	assert.True(t, res.Success)
	assert.Equal(t, "Berhasil memuat data", res.Message)
	assert.Equal(t, data, res.Data)
	assert.Nil(t, res.Errors)
}

func TestErrorResponse(t *testing.T) {
	errDetail := "Validasi gagal pada field email"
	res := response.ErrorResponse("Terjadi kesalahan", errDetail)

	assert.False(t, res.Success)
	assert.Equal(t, "Terjadi kesalahan", res.Message)
	assert.Equal(t, errDetail, res.Errors)
	assert.Nil(t, res.Data)
}
