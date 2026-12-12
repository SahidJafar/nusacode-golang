package postgres

import (
	"tugas4/internal/model/postgres"

	"gorm.io/gorm"
)

// RepositoryProfileInterface adalah kontrak repository ke usecase.
// Repository hanya bertugas menjalankan query CRUD ke database, tanpa logika bisnis.
type RepositoryProfileInterface interface {
	Create(data *postgres.Profile) error
	FindAll(search string, limit, offset int) (data []postgres.Profile, total int64, err error)
	FindById(id int64) (data postgres.Profile, err error)
	FindByEmail(email string) (data postgres.Profile, err error)
	Update(data *postgres.Profile) error
	Delete(id int64) error
}

type RepositoryProfileStruct struct {
	DB *gorm.DB
}

func NewRepositoryProfile(db *gorm.DB) RepositoryProfileInterface {
	return &RepositoryProfileStruct{
		DB: db,
	}
}
