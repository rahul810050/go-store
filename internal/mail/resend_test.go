package mail

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/resend/resend-go/v2"
)

func TestNewResendMailer(t *testing.T) {
	_, err := NewResendMailer("", nil)
	if err != ErrAPIKeyNotFound {
		t.Fatalf("expected ErrAPIKeyNotFound, got %v", err)
	}

	_, err = NewResendMailer("test-api-key", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResendMailerSend(t *testing.T) {
	tests := []struct {
		name    string
		email   Email
		wantErr error
	}{
		{
			name: "missing recipient",
			email: Email{
				From:    "onboarding@resend.dev",
				Subject: "Test",
				Text:    "Hello",
			},
			wantErr: ErrRecipientRequired,
		},
		{
			name: "missing sender",
			email: Email{
				To:      []string{"test@example.com"},
				Subject: "Test",
				Text:    "Hello",
			},
			wantErr: ErrSenderRequired,
		},
		{
			name: "missing subject",
			email: Email{
				From: "onboarding@resend.dev",
				To:   []string{"test@example.com"},
				Text: "Hello",
			},
			wantErr: ErrSubjectRequired,
		},
		{
			name: "missing body",
			email: Email{
				From:    "onboarding@resend.dev",
				To:      []string{"test@example.com"},
				Subject: "Test",
			},
			wantErr: ErrEmailBodyRequired,
		},
	}

	mailer, err := NewResendMailer("test-api-key", nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := mailer.Send(context.Background(), tt.email)
			if err != tt.wantErr {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestResendMailerSendSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		if r.URL.Path != "/emails" {
			t.Errorf("expected /emails, got %s", r.URL.Path)
		}

		if got := r.Header.Get("Authorization"); got != "Bearer test-api-key" {
			t.Errorf("unexpected authorization header: %s", got)
		}

		var payload resend.SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("failed to decode request: %v", err)
			return
		}

		if payload.Subject != "Welcome" {
			t.Errorf("expected subject Welcome, got %s", payload.Subject)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"test-email-id"}`))
	}))
	defer server.Close()

	client := resend.NewCustomClient(server.Client(), "test-api-key")

	baseURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.BaseURL = baseURL

	mailer := &ResendMailer{client: client}

	err = mailer.Send(context.Background(), Email{
		From:    "onboarding@resend.dev",
		To:      []string{"test@example.com"},
		Subject: "Welcome",
		Text:    "Welcome to our store!",
	})
	if err != nil {
		t.Fatalf("expected successful send, got %v", err)
	}
}

func TestResendMailerSendFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{
			"statusCode": 500,
			"message": "Internal server error",
			"name": "internal_server_error"
		}`))
	}))
	defer server.Close()

	client := resend.NewCustomClient(server.Client(), "test-api-key")

	baseURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.BaseURL = baseURL

	mailer := &ResendMailer{client: client}

	err = mailer.Send(context.Background(), Email{
		From:    "onboarding@resend.dev",
		To:      []string{"test@example.com"},
		Subject: "Welcome",
		Text:    "Welcome to our store!",
	})

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
