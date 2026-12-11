package notifications

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	repo "github.com/rahul810050/go-store/internal/adapters/postgresql/sqlc"
)

type Service interface {
	EnqueueEmail(ctx context.Context, recipient string, subject string, htmlBody string, textBody string, idempotencyKey string) error
}

type service struct {
	repo repo.Querier
}

func NewService(db *pgxpool.Pool) Service {
	return &service{
		repo: repo.New(db),
	}
}

func (s *service) EnqueueEmail(ctx context.Context, recipient string, subject string, htmlBody string, textBody string, idempotencyKey string) error {
	recipient = strings.TrimSpace(recipient)
	subject = strings.TrimSpace(subject)
	idempotencyKey = strings.TrimSpace(idempotencyKey)

	switch {
	case recipient == "":
		return ErrRecipientRequired
	case subject == "":
		return ErrSubjectRequired
	case htmlBody == "" && textBody == "":
		return ErrEmailBodyRequired
	case idempotencyKey == "":
		return ErrIdempotencyKeyRequired
	}

	_, err := s.repo.CreateNotification(ctx, repo.CreateNotificationParams{
		Channel:   "email",
		Recipient: recipient,
		Subject:   subject,
		HtmlBody: pgtype.Text{
			String: htmlBody,
			Valid:  htmlBody != "",
		},
		TextBody: pgtype.Text{
			String: textBody,
			Valid:  textBody != "",
		},
		IdempotencyKey: idempotencyKey,
	})

	if err == nil {
		return nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("enqueue email notification: %w", err)
	}

	existing, err := s.repo.GetNotificationByIdempotencyKey(ctx, idempotencyKey)
	if err != nil {
		return fmt.Errorf("get existing notification: %w", err)
	}

	if existing.Recipient != recipient ||
		existing.Subject != subject ||
		existing.HtmlBody.String != htmlBody ||
		existing.HtmlBody.Valid != (htmlBody != "") ||
		existing.TextBody.String != textBody ||
		existing.TextBody.Valid != (textBody != "") {
		return ErrIdempotencyConflict
	}

	return nil
}
