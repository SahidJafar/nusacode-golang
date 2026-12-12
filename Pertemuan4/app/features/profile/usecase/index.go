package usecase

import (
	cacheRepo "tugas4/app/features/profile/repository/cache"
	postgreRepo "tugas4/app/features/profile/repository/postgres"
	dtoFeature "tugas4/app/features/profile/utils/dto"

	dtoCommon "tugas4/common/dto"
)

// UsecaseProfileInterface adalah kontrak usecase ke handler.
// Usecase hanya memanggil repository dan menjalankan proses bisnis,
// tidak boleh ada query database ataupun membaca request (gin.Context) di sini.
type UsecaseProfileInterface interface {
	Create(req dtoFeature.ProfileRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileResponse)
	List(req dtoFeature.ProfileListRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileListResponse)
	Detail(id int64) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileResponse)
	Update(id int64, req dtoFeature.ProfileRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileResponse)
	Delete(id int64) dtoCommon.MetaUsecaseResponse
}

type UsecaseProfileStruct struct {
	RepositoryPostgreProfile postgreRepo.RepositoryProfileInterface
	RepositoryCacheProfile   cacheRepo.RepositoryCacheProfileInterface
}

func NewUsecaseProfile(
	repositoryPostgreProfile postgreRepo.RepositoryProfileInterface,
	repositoryCacheProfile cacheRepo.RepositoryCacheProfileInterface,
) UsecaseProfileInterface {
	return &UsecaseProfileStruct{
		RepositoryPostgreProfile: repositoryPostgreProfile,
		RepositoryCacheProfile:   repositoryCacheProfile,
	}
}
