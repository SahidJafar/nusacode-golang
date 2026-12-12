package usecase

import (
	"net/http"

	dtoFeature "tugas4/app/features/profile/utils/dto"

	dtoCommon "tugas4/common/dto"
)

func (u *UsecaseProfileStruct) List(req dtoFeature.ProfileListRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.ProfileListResponse) {
	offset := (req.Page - 1) * req.Limit

	profiles, total, err := u.RepositoryPostgreProfile.FindAll(req.Search, req.Limit, offset)
	if err != nil {
		return internalError(err), dtoFeature.ProfileListResponse{}
	}

	items := make([]dtoFeature.ProfileResponse, 0, len(profiles))
	for _, profile := range profiles {
		items = append(items, modelToResponse(profile))
	}

	totalPage := int((total + int64(req.Limit) - 1) / int64(req.Limit)) // pembulatan ke atas

	return success(http.StatusOK, "berhasil mengambil data profile"), dtoFeature.ProfileListResponse{
		Items: items,
		Pagination: dtoCommon.Pagination{
			TotalData:   total,
			Limit:       req.Limit,
			TotalPage:   totalPage,
			CurrentPage: req.Page,
		},
	}
}
