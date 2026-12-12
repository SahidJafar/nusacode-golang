package postgres

import (
	"tugas4/internal/model/postgres"
)

func (r *RepositoryProfileStruct) Create(data *postgres.Profile) error {
	return r.DB.Create(data).Error
}

func (r *RepositoryProfileStruct) FindAll(search string, limit, offset int) (data []postgres.Profile, total int64, err error) {
	query := r.DB.Model(&postgres.Profile{})

	if search != "" {
		keyword := "%" + search + "%"
		query = query.Where("full_name ILIKE ? OR email ILIKE ?", keyword, keyword)
	}

	if err = query.Count(&total).Error; err != nil {
		return
	}

	err = query.Order("id ASC").Limit(limit).Offset(offset).Find(&data).Error
	return
}

func (r *RepositoryProfileStruct) FindById(id int64) (data postgres.Profile, err error) {
	err = r.DB.Where("id = ?", id).First(&data).Error
	return
}

func (r *RepositoryProfileStruct) FindByEmail(email string) (data postgres.Profile, err error) {
	err = r.DB.Where("email = ?", email).First(&data).Error
	return
}

func (r *RepositoryProfileStruct) Update(data *postgres.Profile) error {
	// Save meng-update semua kolom (termasuk nilai kosong) berdasarkan primary key
	return r.DB.Save(data).Error
}

func (r *RepositoryProfileStruct) Delete(id int64) error {
	// soft delete: hanya mengisi kolom deleted_at
	return r.DB.Delete(&postgres.Profile{}, id).Error
}
