package usecase

import (
	"errors"
	"net/http"

	dtoFeature "tugas4/app/features/profile/utils/dto"

	dtoCommon "tugas4/common/dto"

	"gorm.io/gorm"
)

func (u *UsecaseProfileStruct) Detail(id int64) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileResponse) {
	// 1. cek cache dulu (jika redis aktif)
	if cached, found := u.RepositoryCacheProfile.Get(id); found {
		return success(http.StatusOK, "berhasil mengambil detail profile (cache)"), cached
	}

	// 2. ambil dari database
	profile, err := u.RepositoryPostgreProfile.FindById(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return failed(http.StatusNotFound, "profile tidak ditemukan", err), dtoFeature.ProfileResponse{}
	}
	if err != nil {
		return internalError(err), dtoFeature.ProfileResponse{}
	}

	// 3. simpan ke cache untuk request berikutnya
	res := modelToResponse(profile)
	u.RepositoryCacheProfile.Set(res)

	return success(http.StatusOK, "berhasil mengambil detail profile"), res
}
