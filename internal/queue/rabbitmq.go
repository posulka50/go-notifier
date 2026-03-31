package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"hermes/internal/model"
)

const (
	Exchange     = "notifications"
	PendingQueue = "notifications.pending"
	RetryQueue   = "notifications.retry"
	DeadQueue    = "notifications.dead"

	PendingKey = "pending"
	RetryKey   = "retry"
	DeadKey    = "dead"
)

type RabbitMQ struct {
	conn         *amqp.Connection
	ch           *amqp.Channel
	retryDelayMs int64
}

func New(url string, retryDelaySeconds int) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}

	r := &RabbitMQ{conn: conn, ch: ch, retryDelayMs: int64(retryDelaySeconds * 1000)}
	if err := r.setup(); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}
	return r, nil
}

func (r *RabbitMQ) setup() error {
	// Main exchange
	if err := r.ch.ExchangeDeclare(Exchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange: %w", err)
	}

	// pending queue
	if _, err := r.ch.QueueDeclare(PendingQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare pending queue: %w", err)
	}
	if err := r.ch.QueueBind(PendingQueue, PendingKey, Exchange, false, nil); err != nil {
		return fmt.Errorf("bind pending queue: %w", err)
	}

	// retry queue: TTL + DLX back to pending
	if _, err := r.ch.QueueDeclare(RetryQueue, true, false, false, false, amqp.Table{
		"x-message-ttl":             r.retryDelayMs,
		"x-dead-letter-exchange":    Exchange,
		"x-dead-letter-routing-key": PendingKey,
	}); err != nil {
		return fmt.Errorf("declare retry queue: %w", err)
	}
	if err := r.ch.QueueBind(RetryQueue, RetryKey, Exchange, false, nil); err != nil {
		return fmt.Errorf("bind retry queue: %w", err)
	}

	// dead queue
	if _, err := r.ch.QueueDeclare(DeadQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dead queue: %w", err)
	}
	if err := r.ch.QueueBind(DeadQueue, DeadKey, Exchange, false, nil); err != nil {
		return fmt.Errorf("bind dead queue: %w", err)
	}

	return nil
}

func (r *RabbitMQ) Publish(ctx context.Context, n *model.Notification, routingKey string) error {
	body, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}

	return r.ch.PublishWithContext(ctx, Exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
		Timestamp:    time.Now(),
	})
}

func (r *RabbitMQ) Consume() (<-chan amqp.Delivery, error) {
	if err := r.ch.Qos(1, 0, false); err != nil {
		return nil, fmt.Errorf("set qos: %w", err)
	}
	return r.ch.Consume(PendingQueue, "", false, false, false, false, nil)
}

func (r *RabbitMQ) Close() {
	if r.ch != nil {
		r.ch.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}
