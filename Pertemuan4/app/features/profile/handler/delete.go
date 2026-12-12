package handler

import (
	"net/http"

	"tugas4/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerProfileStruct) Delete(c *gin.Context) {
	// handling path param
	id, err := paramId(c)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "bad request", "parameter id tidak valid", err, nil)
		return
	}

	// call usecase
	meta := h.UsecaseProfile.Delete(id)
	if meta.Error != nil {
		api.ApiResponse(c, meta.HttpCode, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, meta.HttpCode, meta.Title, meta.Message, nil, nil)
}
