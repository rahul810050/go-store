package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/rahul810050/go-store/internal/mail"
)

func TestResendIntegration(t *testing.T) {
	if err := godotenv.Load("../.env"); err != nil {
        t.Fatalf("failed to load .env: %v", err)
    }

    apiKey := os.Getenv("RESEND_API_KEY")
    if apiKey == "" {
        t.Skip("RESEND_API_KEY not configured")
    }

	from := os.Getenv("MAIL_FROM")
	if from == "" {
		from = "onboarding@resend.dev"
	}

	to := os.Getenv("TEST_EMAIL")
	if to == "" {
		t.Skip("TEST_EMAIL not configured")
	}

	mailer, err := mail.NewResendMailer(apiKey, nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err = mailer.Send(ctx, mail.Email{
		From:    from,
		To:      []string{to},
		Subject: "Go Store - Resend Integration Test",
		Text:    "Your Go Store email integration is working!",
	})
	if err != nil {
		t.Fatalf("failed to send test email: %v", err)
	}
}