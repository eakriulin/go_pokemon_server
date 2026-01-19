package errors

import (
	"fmt"
	"net/http"
)

type HTTPError struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
}

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(statusCode int, message string) *HTTPError {
	return &HTTPError{
		StatusCode: statusCode,
		Message:    message,
	}
}

func BadRequest(message string) *HTTPError {
	return NewHTTPError(http.StatusBadRequest, message)
}

func BadRequestf(format string, args ...any) *HTTPError {
	return BadRequest(fmt.Sprintf(format, args...))
}

func NotFound(message string) *HTTPError {
	return NewHTTPError(http.StatusNotFound, message)
}

func NotFoundf(format string, args ...any) *HTTPError {
	return NotFound(fmt.Sprintf(format, args...))
}

func InternalServerError(message string) *HTTPError {
	return NewHTTPError(http.StatusInternalServerError, message)
}

func InternalServerErrorf(format string, args ...any) *HTTPError {
	return InternalServerError(fmt.Sprintf(format, args...))
}

func IsHTTPError(err error) bool {
	_, ok := err.(*HTTPError)
	return ok
}

func GetHTTPError(err error) *HTTPError {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr
	}
	return nil
}
