package handler

import (
	"net/http"

	"tugas4/app/features/profile/utils/dto"
	"tugas4/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerProfileStruct) Create(c *gin.Context) {
	// handling request body + validasi
	var req dto.ProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "bad request", "request body tidak valid", err, nil)
		return
	}

	// call usecase
	meta, data := h.UsecaseProfile.Create(req)
	if meta.Error != nil {
		api.ApiResponse(c, meta.HttpCode, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, meta.HttpCode, meta.Title, meta.Message, nil, data)
}
