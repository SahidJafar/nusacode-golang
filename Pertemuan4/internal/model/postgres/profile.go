package postgres

import (
	"time"

	"gorm.io/gorm"
)

// Profile adalah representasi tabel "profile" di database.
type Profile struct {
	Id        int64          `gorm:"column:id;primaryKey;autoIncrement"`
	FullName  string         `gorm:"column:full_name;type:varchar(150);not null"`
	Email     string         `gorm:"column:email;type:varchar(150);not null;uniqueIndex:idx_profile_email,where:deleted_at IS NULL"`
	Phone     string         `gorm:"column:phone;type:varchar(20)"`
	Gender    string         `gorm:"column:gender;type:varchar(10)"`
	BirthDate *time.Time     `gorm:"column:birth_date;type:date"`
	Address   string         `gorm:"column:address;type:text"`
	Bio       string         `gorm:"column:bio;type:text"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"` // soft delete
}

func (Profile) TableName() string {
	return "profile"
}
