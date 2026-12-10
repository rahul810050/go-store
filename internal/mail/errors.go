package mail

import "errors"

var (
	ErrAPIKeyNotFound    = errors.New("resend API key is required")
	ErrRecipientRequired = errors.New("at least one recipient is required")
	ErrSenderRequired    = errors.New("sender email is required")
	ErrSubjectRequired   = errors.New("email subject is required")
	ErrEmailBodyRequired = errors.New("email body is required")
)
