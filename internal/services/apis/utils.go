package apis

import (
	"fmt"
	"net"
)

type TransientServerError struct {
	StatusCode int
}

func (e *TransientServerError) Error() string {
	return fmt.Sprintf("Transient server error: %d", e.StatusCode)
}

func CheckErrorIsTransient(err error) bool {
	if _, ok := err.(*TransientServerError); ok {
		return true
	}

	if netErr, ok := err.(net.Error); ok {
		return netErr.Timeout()
	}

	if _, ok := err.(*net.DNSError); ok {
		return true
	}

	if opErr, ok := err.(*net.OpError); ok {
		return opErr.Temporary() || opErr.Timeout()
	}

	return false
}

func WithRetry[T any](maxAttempts int, fn func() (T, error)) (T, error) {
	var result T
	var err error

	for range maxAttempts {
		result, err = fn()

		if err == nil {
			break
		}

		if !CheckErrorIsTransient(err) {
			return result, err
		}
	}

	return result, err
}
