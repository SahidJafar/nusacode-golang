package handler

import (
	"net/http"

	"tugas4/app/features/profile/utils/dto"
	"tugas4/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerProfileStruct) List(c *gin.Context) {
	// handling query param: ?page=1&limit=10&search=budi
	var req dto.ProfileListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "bad request", "query param tidak valid", err, nil)
		return
	}

	// call usecase
	meta, data := h.UsecaseProfile.List(req)
	if meta.Error != nil {
		api.ApiResponse(c, meta.HttpCode, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, meta.HttpCode, meta.Title, meta.Message, nil, data)
}
