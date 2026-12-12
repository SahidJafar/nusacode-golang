package usecase

import (
	"errors"
	"fmt"
	"net/http"

	dtoFeature "tugas4/app/features/profile/utils/dto"

	dtoCommon "tugas4/common/dto"

	"gorm.io/gorm"
)

func (u *UsecaseProfileStruct) Update(id int64, req dtoFeature.ProfileRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileResponse) {
	// 1. pastikan profile ada
	profile, err := u.RepositoryPostgreProfile.FindById(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return failed(http.StatusNotFound, "profile tidak ditemukan", err), dtoFeature.ProfileResponse{}
	}
	if err != nil {
		return internalError(err), dtoFeature.ProfileResponse{}
	}

	// 2. jika email diganti, pastikan tidak dipakai profile lain
	if req.Email != profile.Email {
		other, err := u.RepositoryPostgreProfile.FindByEmail(req.Email)
		if err == nil && other.Id != id {
			return failed(http.StatusConflict, "email sudah digunakan", fmt.Errorf("email %s already exist", req.Email)), dtoFeature.ProfileResponse{}
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return internalError(err), dtoFeature.ProfileResponse{}
		}
	}

	// 3. mapping request ke model lalu simpan
	if err := requestToModel(req, &profile); err != nil {
		return failed(http.StatusBadRequest, "format birth_date harus YYYY-MM-DD", err), dtoFeature.ProfileResponse{}
	}

	if err := u.RepositoryPostgreProfile.Update(&profile); err != nil {
		return internalError(err), dtoFeature.ProfileResponse{}
	}

	// 4. hapus cache lama supaya detail selalu data terbaru
	u.RepositoryCacheProfile.Delete(id)

	return success(http.StatusOK, "profile berhasil diperbarui"), modelToResponse(profile)
}
