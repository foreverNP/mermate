package dtos

const (
	ErrCodeBadRequest  = "bad_request"
	ErrTitleBadRequest = "Bad Request"

	ErrCodeUnauthorized  = "unauthorized"
	ErrTitleUnauthorized = "Unauthorized"

	ErrCodeNotFound  = "not_found"
	ErrTitleNotFound = "Not Found"

	ErrCodeInternalServer  = "internal_server_error"
	ErrTitleInternalServer = "Internal Server Error"

	ErrCodeConflict  = "conflict"
	ErrTitleConflict = "Conflict"
)

type ErrorResponse struct {
	Code   string `json:"code"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}
