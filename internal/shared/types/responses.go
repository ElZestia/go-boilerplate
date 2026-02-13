package types

// ErrorResponse represents a generic JSON error response structure
// This is the base structure returned by all error responses
type ErrorResponse struct {
	Error   string                 `json:"error" example:"error_code"`
	Message string                 `json:"message" example:"Error description"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ValidationErrorFields represents field-level validation errors
type ValidationErrorFields struct {
	Fields map[string]string `json:"fields" example:"email:must be a valid email address,password:must be at least 8 characters long"`
}

// BadRequestResponse represents a 400 Bad Request error response
// @Description Bad Request - The request was malformed or contains invalid data
type BadRequestResponse struct {
	Error   string                 `json:"error" example:"bad_request"`
	Message string                 `json:"message" example:"Invalid request body"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ValidationErrorResponse represents a 400 validation error response with field details
// @Description Validation Error - The request failed validation checks
type ValidationErrorResponse struct {
	Error   string                       `json:"error" example:"validation_error"`
	Message string                       `json:"message" example:"validation failed"`
	Details ValidationErrorDetailsWrapper `json:"details"`
}

// ValidationErrorDetailsWrapper wraps the fields map for validation errors
type ValidationErrorDetailsWrapper struct {
	Fields map[string]string `json:"fields" example:"email:must be a valid email address,password:must be at least 8 characters long"`
}

// UnauthorizedResponse represents a 401 Unauthorized error response
// @Description Unauthorized - Authentication is required or has failed
type UnauthorizedResponse struct {
	Error   string                 `json:"error" example:"unauthorized"`
	Message string                 `json:"message" example:"Invalid or expired authentication token"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ForbiddenResponse represents a 403 Forbidden error response
// @Description Forbidden - The authenticated user does not have permission for this resource
type ForbiddenResponse struct {
	Error   string                 `json:"error" example:"forbidden"`
	Message string                 `json:"message" example:"You do not have permission to access this resource"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// NotFoundResponse represents a 404 Not Found error response
// @Description Not Found - The requested resource does not exist
type NotFoundResponse struct {
	Error   string                 `json:"error" example:"not_found"`
	Message string                 `json:"message" example:"Resource not found"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ConflictResponse represents a 409 Conflict error response
// @Description Conflict - The request conflicts with the current state of the resource
type ConflictResponse struct {
	Error   string                 `json:"error" example:"conflict"`
	Message string                 `json:"message" example:"Email already registered"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// InternalServerErrorResponse represents a 500 Internal Server Error response
// @Description Internal Server Error - An unexpected error occurred on the server
type InternalServerErrorResponse struct {
	Error   string                 `json:"error" example:"internal_error"`
	Message string                 `json:"message" example:"internal server error"`
	Details map[string]interface{} `json:"details,omitempty"`
}
