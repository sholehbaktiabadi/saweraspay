package saweraspay

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by request validation.
var (
	ErrEmptyMessage     = errors.New("saweraspay: message is required")
	ErrInvalidAmount    = errors.New("saweraspay: amount must be > 0")
	ErrInvalidPayment   = errors.New("saweraspay: payment_type must be one of qris, gopay, dana")
	ErrEmptyEmail       = errors.New("saweraspay: customer email is required")
	ErrEmptyFirstName   = errors.New("saweraspay: customer first_name is required")
	ErrMissingUsername  = errors.New("saweraspay: client username is required")
	ErrMissingUserID    = errors.New("saweraspay: client userID is required")
)

// APIError is returned when Saweria responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("saweraspay: api error status=%d body=%s", e.StatusCode, e.Body)
}
