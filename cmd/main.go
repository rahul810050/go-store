package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rahul810050/go-store/internal/env"
	"github.com/rahul810050/go-store/internal/mail"
	"github.com/rahul810050/go-store/internal/notifications"
	"github.com/rahul810050/go-store/internal/webhooks"
	"github.com/razorpay/razorpay-go"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	cfg := Config{
		addr: ":8080",
		db: dbConfig{
			dbstr: env.GetString("DATABASE_URL", "host=localhost user=postgres password=random123 dbname=ecom sslmode=disable"),
		},
		RazorpayKeyID:         env.GetString("RAZORPAY_KEY_ID", ""),
		RazorpayKeySecret:     env.GetString("RAZORPAY_KEY_SECRET", ""),
		RazorpayWebhookSecret: env.GetString("RAZORPAY_WEBHOOK_SECRET", ""),
		ResendAPIKey:          env.GetString("RESEND_API_KEY", ""),
		MailFrom:              env.GetString("MAIL_FROM", "onboarding@resend.dev"),
	}

	if cfg.RazorpayKeyID == "" || cfg.RazorpayKeySecret == "" {
		log.Fatal("Razorpay API credentials are missing")
	}
	if cfg.RazorpayWebhookSecret == "" {
		log.Fatal("Razorpay webhook secret is missing")
	}

	var mailer mail.Mailer
	if cfg.ResendAPIKey != "" {
		resendMailer, err := mail.NewResendMailer(cfg.ResendAPIKey, nil)
		if err != nil {
			log.Fatal("Failed to initialize resend mailer", err)
		}
		mailer = resendMailer
	}

	// logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	poolConfig, err := pgxpool.ParseConfig(cfg.db.dbstr)
	if err != nil {
		log.Fatal("failed to parse database config:", err)
	}

	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET pg_trgm.similarity_threshold = 0.25")
		return err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatal("failed to create database pool:", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	log.Println("database connected successfully")

	// creating Razorpay client
	razorpayClient := razorpay.NewClient(
		cfg.RazorpayKeyID,
		cfg.RazorpayKeySecret,
	)

	api := application{
		cfg:            cfg,
		db:             pool,
		razorpayClient: razorpayClient,
		mailer:         mailer,
	}
	// start workers
	webhookWorker := webhooks.NewWorker(pool)
	workerDone := make(chan struct{})

	go func() {
		defer close(workerDone)
		webhookWorker.Run(ctx, 5*time.Second)
	}()

	// notification worker
	var notificationDone chan struct{}

	if mailer != nil {
		notificationWorker := notifications.NewWorker(pool, mailer, cfg.MailFrom)
		notificationDone = make(chan struct{})

		go func() {
			defer close(notificationDone)
			notificationWorker.Run(ctx, 5*time.Second)
		}()

		log.Println("notification worker started")
	} else {
		log.Println("notification worker disabled: Resend API key is not configured")
	}

	if err := api.run(ctx, api.mount()); err != nil {
		slog.Error("error while running the server", "error", err)
	}

	stop()
	<-workerDone
	if notificationDone != nil {
		<-notificationDone
	}
	log.Println("application shutdown complete")

}
