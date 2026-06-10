package errors

import "net/http"

type AppError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(statusCode int, message string, details string) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message:    message,
		Details:    details,
	}
}

func BadRequest(msg string, details string) *AppError {
	return NewAppError(http.StatusBadRequest, msg, details)
}

func Unauthorized(msg string, details string) *AppError {
	return NewAppError(http.StatusUnauthorized, msg, details)
}

func NotFound(msg string, details string) *AppError {
	return NewAppError(http.StatusNotFound, msg, details)
}

func Internal(msg string, details string) *AppError {
	return NewAppError(http.StatusInternalServerError, msg, details)
}
