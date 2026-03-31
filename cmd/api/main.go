package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"hermes/internal/api"
	"hermes/internal/config"
	"hermes/internal/queue"
	"hermes/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()

	db := mustConnectPostgres(ctx, cfg.PostgresURL)
	defer db.Close()

	rmq := mustConnectRabbitMQ(cfg.RabbitMQURL, cfg.RetryDelaySeconds)
	defer rmq.Close()

	repo := repository.New(db)
	handler := api.NewHandler(repo, rmq)
	router := api.NewRouter(handler)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		log.Printf("[api] listening on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[api] shutting down")
	shutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}

func mustConnectPostgres(ctx context.Context, url string) *pgxpool.Pool {
	for i := 1; i <= 10; i++ {
		db, err := pgxpool.New(ctx, url)
		if err == nil {
			if pingErr := db.Ping(ctx); pingErr == nil {
				log.Println("[api] connected to postgres")
				return db
			}
			db.Close()
		}
		log.Printf("[api] waiting for postgres (%d/10)...", i)
		time.Sleep(3 * time.Second)
	}
	log.Fatal("[api] could not connect to postgres")
	return nil
}

func mustConnectRabbitMQ(url string, retryDelay int) *queue.RabbitMQ {
	for i := 1; i <= 10; i++ {
		rmq, err := queue.New(url, retryDelay)
		if err == nil {
			log.Println("[api] connected to rabbitmq")
			return rmq
		}
		log.Printf("[api] waiting for rabbitmq (%d/10): %v", i, err)
		time.Sleep(3 * time.Second)
	}
	log.Fatal("[api] could not connect to rabbitmq")
	return nil
}
