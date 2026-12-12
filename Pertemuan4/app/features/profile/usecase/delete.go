package usecase

import (
	"errors"
	"net/http"

	dtoCommon "tugas4/common/dto"

	"gorm.io/gorm"
)

func (u *UsecaseProfileStruct) Delete(id int64) dtoCommon.MetaUsecaseResponse {
	// 1. pastikan profile ada
	_, err := u.RepositoryPostgreProfile.FindById(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return failed(http.StatusNotFound, "profile tidak ditemukan", err)
	}
	if err != nil {
		return internalError(err)
	}

	// 2. hapus (soft delete) dan bersihkan cache
	if err := u.RepositoryPostgreProfile.Delete(id); err != nil {
		return internalError(err)
	}
	u.RepositoryCacheProfile.Delete(id)

	return success(http.StatusOK, "profile berhasil dihapus")
}
