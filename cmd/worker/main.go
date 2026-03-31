package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"hermes/internal/config"
	"hermes/internal/queue"
	"hermes/internal/repository"
	"hermes/internal/sender"
	"hermes/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db := mustConnectPostgres(ctx, cfg.PostgresURL)
	defer db.Close()

	rmq := mustConnectRabbitMQ(cfg.RabbitMQURL, cfg.RetryDelaySeconds)
	defer rmq.Close()

	repo := repository.New(db)
	emailSender := sender.NewEmail(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	webhookSender := sender.NewWebhook()

	w := worker.New(repo, rmq, emailSender, webhookSender, cfg.MaxRetryAttempts)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("[worker] shutting down")
		cancel()
	}()

	if err := w.Run(ctx); err != nil {
		log.Printf("[worker] stopped: %v", err)
	}
}

func mustConnectPostgres(ctx context.Context, url string) *pgxpool.Pool {
	for i := 1; i <= 10; i++ {
		db, err := pgxpool.New(ctx, url)
		if err == nil {
			if pingErr := db.Ping(ctx); pingErr == nil {
				log.Println("[worker] connected to postgres")
				return db
			}
			db.Close()
		}
		log.Printf("[worker] waiting for postgres (%d/10)...", i)
		time.Sleep(3 * time.Second)
	}
	log.Fatal("[worker] could not connect to postgres")
	return nil
}

func mustConnectRabbitMQ(url string, retryDelay int) *queue.RabbitMQ {
	for i := 1; i <= 10; i++ {
		rmq, err := queue.New(url, retryDelay)
		if err == nil {
			log.Println("[worker] connected to rabbitmq")
			return rmq
		}
		log.Printf("[worker] waiting for rabbitmq (%d/10): %v", i, err)
		time.Sleep(3 * time.Second)
	}
	log.Fatal("[worker] could not connect to rabbitmq")
	return nil
}
