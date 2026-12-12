package api

import (
	"tugas4/common/dto"
	"tugas4/common/handler/log"
	"tugas4/common/helper"

	"github.com/gin-gonic/gin"
)

// ApiResponse mengirim response JSON dengan format standar dan menghentikan chain handler.
func ApiResponse(ctx *gin.Context, httpCode int, title, message string, err error, data any) {
	meta := dto.ApiResponseMeta{
		Title:   title,
		Message: message,
		Time:    helper.TimeRfc3339(),
	}

	if err != nil {
		log.Logrus("error", err.Error())
		meta.Error = err.Error()
	}

	ctx.AbortWithStatusJSON(httpCode, dto.ApiResponse{
		Meta: meta,
		Data: data,
	})
}
