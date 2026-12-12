package usecase

import (
	"net/http"
	"time"

	dtoFeature "tugas4/app/features/profile/utils/dto"
	"tugas4/internal/model/postgres"

	dtoCommon "tugas4/common/dto"
)

const dateLayout = "2006-01-02"

func success(httpCode int, message string) dtoCommon.MetaUsecaseResponse {
	return dtoCommon.MetaUsecaseResponse{
		HttpCode: httpCode,
		Title:    "success",
		Message:  message,
	}
}

func failed(httpCode int, message string, err error) dtoCommon.MetaUsecaseResponse {
	return dtoCommon.MetaUsecaseResponse{
		HttpCode: httpCode,
		Title:    "failed",
		Message:  message,
		Error:    err,
	}
}

func internalError(err error) dtoCommon.MetaUsecaseResponse {
	return failed(http.StatusInternalServerError, "terjadi kesalahan pada server", err)
}

// requestToModel memindahkan data request ke model (dipakai create & update).
func requestToModel(req dtoFeature.ProfileRequest, model *postgres.Profile) error {
	model.FullName = req.FullName
	model.Email = req.Email
	model.Phone = req.Phone
	model.Gender = req.Gender
	model.Address = req.Address
	model.Bio = req.Bio
	model.BirthDate = nil

	if req.BirthDate != "" {
		birthDate, err := time.Parse(dateLayout, req.BirthDate)
		if err != nil {
			return err
		}
		model.BirthDate = &birthDate
	}
	return nil
}

// modelToResponse mengubah model database menjadi response untuk client.
func modelToResponse(model postgres.Profile) dtoFeature.ProfileResponse {
	res := dtoFeature.ProfileResponse{
		Id:        model.Id,
		FullName:  model.FullName,
		Email:     model.Email,
		Phone:     model.Phone,
		Gender:    model.Gender,
		Address:   model.Address,
		Bio:       model.Bio,
		CreatedAt: model.CreatedAt.Format(time.RFC3339),
		UpdatedAt: model.UpdatedAt.Format(time.RFC3339),
	}

	if model.BirthDate != nil {
		res.BirthDate = model.BirthDate.Format(dateLayout)
	}
	return res
}
