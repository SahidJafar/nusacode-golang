package handler

import (
	"fmt"
	"strconv"

	"tugas4/app/features/profile/usecase"

	"github.com/gin-gonic/gin"
)

// HandlerProfileInterface adalah kontrak handler ke route.
// Handler hanya membaca request (body, param, query), memanggil usecase, lalu mengirim response.
type HandlerProfileInterface interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	Detail(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type HandlerProfileStruct struct {
	UsecaseProfile usecase.UsecaseProfileInterface
}

func NewHandlerProfile(usecaseProfile usecase.UsecaseProfileInterface) HandlerProfileInterface {
	return &HandlerProfileStruct{
		UsecaseProfile: usecaseProfile,
	}
}

// paramId membaca path param ":id" dan memastikan berupa angka positif.
func paramId(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("id harus berupa angka positif")
	}
	return id, nil
}
