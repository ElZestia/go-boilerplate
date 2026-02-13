package validation

import (
	"github.com/pengepulls/celestci-marshall/internal/shared/errors"
	"github.com/pengepulls/celestci-marshall/internal/shared/types"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
	MinPageSize     = 1
)

// ValidatePageRequest validates and normalizes pagination parameters
// Sets defaults: page=1, page_size=20
// Enforces bounds: page >= 1, page_size between 1 and 100
func ValidatePageRequest(req *types.PageRequest) error {
	// Set defaults if not provided
	if req.Page <= 0 {
		req.Page = DefaultPage
	}
	
	if req.PageSize <= 0 {
		req.PageSize = DefaultPageSize
	}
	
	// Validate bounds
	if req.Page < 1 {
		return errors.NewValidationError("page must be greater than or equal to 1")
	}
	
	if req.PageSize < MinPageSize {
		return errors.NewValidationError("page_size must be greater than or equal to 1")
	}
	
	if req.PageSize > MaxPageSize {
		return errors.NewValidationError("page_size must be less than or equal to 100")
	}
	
	return nil
}

// CalculateOffset converts page and page_size to database offset
func CalculateOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}
