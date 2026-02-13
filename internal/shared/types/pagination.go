package types

// PageRequest represents pagination query parameters for list endpoints
// @Description Standard pagination request parameters
type PageRequest struct {
	Page     int `query:"page" validate:"omitempty,page_number" json:"page" example:"1"`
	PageSize int `query:"page_size" validate:"omitempty,page_size_range" json:"page_size" example:"20"`
}

// PageResponse represents a paginated response with metadata
// @Description Generic paginated response wrapper with data and pagination metadata
type PageResponse[T any] struct {
	Data       []T   `json:"data" example:"[]"`
	Page       int   `json:"page" example:"1"`
	PageSize   int   `json:"page_size" example:"20"`
	Total      int64 `json:"total" example:"100"`
	TotalPages int   `json:"total_pages" example:"5"`
}

// ToPageResponse constructs a PageResponse from data and pagination parameters
// It automatically calculates total_pages based on total and page_size
func ToPageResponse[T any](data []T, page, pageSize int, total int64) PageResponse[T] {
	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}
	
	// Handle edge case where there's no data
	if total == 0 {
		totalPages = 0
	}
	
	return PageResponse[T]{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}
