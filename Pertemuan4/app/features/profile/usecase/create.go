package usecase

import (
	"errors"
	"fmt"
	"net/http"

	dtoFeature "tugas4/app/features/profile/utils/dto"
	"tugas4/internal/model/postgres"

	dtoCommon "tugas4/common/dto"

	"gorm.io/gorm"
)

func (u *UsecaseProfileStruct) Create(req dtoFeature.ProfileRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileResponse) {
	// 1. pastikan email belum dipakai profile lain
	_, err := u.RepositoryPostgreProfile.FindByEmail(req.Email)
	if err == nil {
		return failed(http.StatusConflict, "email sudah digunakan", fmt.Errorf("email %s already exist", req.Email)), dtoFeature.ProfileResponse{}
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return internalError(err), dtoFeature.ProfileResponse{}
	}

	// 2. mapping request ke model
	var profile postgres.Profile
	if err := requestToModel(req, &profile); err != nil {
		return failed(http.StatusBadRequest, "format birth_date harus YYYY-MM-DD", err), dtoFeature.ProfileResponse{}
	}

	// 3. simpan ke database
	if err := u.RepositoryPostgreProfile.Create(&profile); err != nil {
		return internalError(err), dtoFeature.ProfileResponse{}
	}

	return success(http.StatusCreated, "profile berhasil dibuat"), modelToResponse(profile)
}
