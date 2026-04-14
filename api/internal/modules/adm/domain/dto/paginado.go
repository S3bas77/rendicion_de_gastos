package dto

type PagedResponse[T any] struct {
	Data         []T   `json:"data"` // El tipo de Data es genérico (T)
	TotalRecords int64 `json:"totalRecords"`
	Page         int   `json:"page"`
	PageSize     int   `json:"pageSize"`
}
