package dto

// ApiResponse adalah format standar semua response API.
type ApiResponse struct {
	Meta ApiResponseMeta `json:"meta"`
	Data any             `json:"data"`
}

type ApiResponseMeta struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
	Time    string `json:"time"`
}

// Pagination dipakai untuk response list data.
type Pagination struct {
	TotalData   int64 `json:"total_data"`
	Limit       int   `json:"limit"`
	TotalPage   int   `json:"total_page"`
	CurrentPage int   `json:"current_page"`
}

// MetaUsecaseResponse adalah kontrak hasil usecase ke handler.
// HttpCode diisi usecase supaya handler cukup meneruskan ke client.
type MetaUsecaseResponse struct {
	HttpCode int
	Title    string
	Message  string
	Error    error
}
