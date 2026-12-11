package notifications

import "errors"

var (
	ErrRecipientRequired      = errors.New("notification recipient is required")
	ErrSubjectRequired        = errors.New("notification subject is required")
	ErrEmailBodyRequired      = errors.New("notification email body is required")
	ErrIdempotencyKeyRequired = errors.New("notification idempotency key is required")
	ErrIdempotencyConflict    = errors.New("idempotency key already used with different notification data")
)
