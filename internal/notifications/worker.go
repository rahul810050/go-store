package notifications

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	repo "github.com/rahul810050/go-store/internal/adapters/postgresql/sqlc"
	"github.com/rahul810050/go-store/internal/mail"
)

type worker struct {
	repo   repo.Querier
	mailer mail.Mailer
	from   string
}

func NewWorker(db *pgxpool.Pool, mailer mail.Mailer, from string) *worker {
	return &worker{
		repo:   repo.New(db),
		mailer: mailer,
		from:   from,
	}
}

func (w *worker) ProcessClaimedNotification(ctx context.Context, notification repo.NotificationOutbox) error {
	email := mail.Email{
		From:    w.from,
		To:      []string{notification.Recipient},
		Subject: notification.Subject,
	}

	if notification.HtmlBody.Valid {
		email.HTML = notification.HtmlBody.String
	}
	if notification.TextBody.Valid {
		email.Text = notification.TextBody.String
	}

	if err := w.mailer.Send(ctx, email); err != nil {
		markErr := w.repo.MarkNotificationAsFailed(ctx, repo.MarkNotificationAsFailedParams{
			ID: notification.ID,
			LastError: pgtype.Text{
				String: err.Error(),
				Valid:  true,
			},
		})

		if markErr != nil {
			return fmt.Errorf("send notification: %w; mark as failed: %v", err, markErr)
		}

		return fmt.Errorf("send notification: %w", err)
	}

	if err := w.repo.MarkNotificationAsSent(ctx, notification.ID); err != nil {
		return fmt.Errorf("mark notification as sent: %w", err)
	}

	return nil
}

func (w *worker) RunOnce(ctx context.Context) error {
	if err := w.repo.RecoverStaleNotifications(ctx); err != nil {
		return fmt.Errorf("recover stale notifications: %w", err)
	}

	for i := 0; i < 100; i++ {
		notification, err := w.repo.ClaimPendingNotification(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("claim notification: %w", err)
		}

		if err := w.ProcessClaimedNotification(ctx, notification); err != nil {
			log.Printf("notification %d processing failed: %v", notification.ID, err)
		}
	}
	return nil
}

func (w *worker) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := w.RunOnce(ctx); err != nil {
			log.Printf("notification worker error: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
