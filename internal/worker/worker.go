package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"hermes/internal/model"
	"hermes/internal/queue"
	"hermes/internal/repository"
	"hermes/internal/sender"
)

type Worker struct {
	repo    *repository.NotificationRepo
	q       *queue.RabbitMQ
	email   *sender.EmailSender
	webhook *sender.WebhookSender
	maxTry  int
}

func New(
	repo *repository.NotificationRepo,
	q *queue.RabbitMQ,
	email *sender.EmailSender,
	webhook *sender.WebhookSender,
	maxTry int,
) *Worker {
	return &Worker{repo: repo, q: q, email: email, webhook: webhook, maxTry: maxTry}
}

func (w *Worker) Run(ctx context.Context) error {
	msgs, err := w.q.Consume()
	if err != nil {
		return fmt.Errorf("start consumer: %w", err)
	}

	log.Println("[worker] started, waiting for messages")

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-msgs:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}
			w.handle(ctx, msg)
		}
	}
}

func (w *Worker) handle(ctx context.Context, msg amqp.Delivery) {
	var n model.Notification
	if err := json.Unmarshal(msg.Body, &n); err != nil {
		log.Printf("[worker] ERROR unmarshal: %v", err)
		_ = msg.Nack(false, false)
		return
	}

	log.Printf("[worker] processing %s (type=%s attempt=%d)", n.ID, n.Type, n.Attempts)

	_ = w.repo.UpdateStatus(ctx, n.ID, model.StatusProcessing, "")

	sendErr := w.dispatch(ctx, &n)

	if sendErr == nil {
		log.Printf("[worker] sent %s", n.ID)
		_ = w.repo.UpdateStatus(ctx, n.ID, model.StatusSent, "")
		_ = msg.Ack(false)
		return
	}

	log.Printf("[worker] ERROR sending %s: %v", n.ID, sendErr)

	n.Attempts++

	if n.Attempts >= w.maxTry {
		log.Printf("[worker] dead %s after %d attempts", n.ID, n.Attempts)
		_ = w.repo.UpdateStatusAndAttempts(ctx, n.ID, model.StatusDead, n.Attempts, sendErr.Error())
		_ = w.q.Publish(ctx, &n, queue.DeadKey)
	} else {
		log.Printf("[worker] retry %s (attempt %d/%d)", n.ID, n.Attempts, w.maxTry)
		_ = w.repo.UpdateStatusAndAttempts(ctx, n.ID, model.StatusRetrying, n.Attempts, sendErr.Error())
		_ = w.q.Publish(ctx, &n, queue.RetryKey)
	}

	_ = msg.Ack(false)
}

func (w *Worker) dispatch(ctx context.Context, n *model.Notification) error {
	switch n.Type {
	case model.TypeEmail:
		return w.email.Send(ctx, n.Recipient, n.Subject, n.Body)
	case model.TypeWebhook:
		return w.webhook.Send(ctx, n.WebhookURL, n)
	default:
		return fmt.Errorf("unknown type: %s", n.Type)
	}
}
