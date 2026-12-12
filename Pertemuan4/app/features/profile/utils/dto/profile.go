package dto

import "tugas4/common/dto"

// ProfileRequest dipakai untuk create dan update (PUT = ganti seluruh data).
type ProfileRequest struct {
	FullName  string `json:"full_name" binding:"required,min=3,max=150"`
	Email     string `json:"email" binding:"required,email,max=150"`
	Phone     string `json:"phone" binding:"omitempty,numeric,min=8,max=20"`
	Gender    string `json:"gender" binding:"omitempty,oneof=male female"`
	BirthDate string `json:"birth_date" binding:"omitempty,datetime=2006-01-02"`
	Address   string `json:"address" binding:"omitempty,max=500"`
	Bio       string `json:"bio" binding:"omitempty,max=1000"`
}

// ProfileListRequest adalah query param untuk list profile.
type ProfileListRequest struct {
	Page   int    `form:"page,default=1" binding:"min=1"`
	Limit  int    `form:"limit,default=10" binding:"min=1,max=100"`
	Search string `form:"search"` // cari berdasarkan nama atau email
}

type ProfileResponse struct {
	Id        int64  `json:"id"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Gender    string `json:"gender"`
	BirthDate string `json:"birth_date"`
	Address   string `json:"address"`
	Bio       string `json:"bio"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ProfileListResponse struct {
	Items      []ProfileResponse `json:"items"`
	Pagination dto.Pagination    `json:"pagination"`
}
