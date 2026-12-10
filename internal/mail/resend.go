package mail

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/resend/resend-go/v2"
)

type ResendMailer struct {
	client *resend.Client
}

func NewResendMailer(apiKey string, httpClient *http.Client) (*ResendMailer, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, ErrAPIKeyNotFound
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &ResendMailer{
		client: resend.NewCustomClient(httpClient, apiKey),
	}, nil
}

func (m *ResendMailer) Send(ctx context.Context, email Email) error {
	if len(email.To) == 0 {
		return ErrRecipientRequired
	}

	for _, to := range email.To {
		if strings.TrimSpace(to) == "" {
			return ErrRecipientRequired
		}
	}

	if strings.TrimSpace(email.From) == "" {
		return ErrSenderRequired
	}

	if strings.TrimSpace(email.Subject) == "" {
		return ErrSubjectRequired
	}

	if email.HTML == "" && email.Text == "" {
		return ErrEmailBodyRequired
	}

	params := &resend.SendEmailRequest{
		From:    email.From,
		To:      email.To,
		Subject: email.Subject,
		Html:    email.HTML,
		Text:    email.Text,
	}

	_, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return fmt.Errorf("send email through resend: %w", err)
	}

	return nil
}
