package route

import (
	"time"

	"tugas4/app/features/profile/handler"
	"tugas4/app/features/profile/repository/cache"
	"tugas4/app/features/profile/repository/postgres"
	"tugas4/app/features/profile/usecase"
	"tugas4/common/config/postgre"
	"tugas4/common/config/redis"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// DomainProfile merangkai dependency (repository -> usecase -> handler) dan mendaftarkan route.
func DomainProfile(ginEngine *gin.Engine) {
	cacheTTL := time.Duration(viper.GetInt("redis.ttl_minute")) * time.Minute

	repositoryPostgreProfile := postgres.NewRepositoryProfile(postgre.ClientPostgre)
	repositoryCacheProfile := cache.NewRepositoryCacheProfile(redis.ClientsRedis, cacheTTL)
	usecaseProfile := usecase.NewUsecaseProfile(repositoryPostgreProfile, repositoryCacheProfile)
	handlerProfile := handler.NewHandlerProfile(usecaseProfile)

	v1 := ginEngine.Group("/tugas4/v1/profiles")
	v1.POST("", handlerProfile.Create)
	v1.GET("", handlerProfile.List)
	v1.GET("/:id", handlerProfile.Detail)
	v1.PUT("/:id", handlerProfile.Update)
	v1.DELETE("/:id", handlerProfile.Delete)
}
