package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationType string
type NotificationStatus string

const (
	TypeEmail   NotificationType = "email"
	TypeWebhook NotificationType = "webhook"

	StatusPending    NotificationStatus = "pending"
	StatusProcessing NotificationStatus = "processing"
	StatusSent       NotificationStatus = "sent"
	StatusFailed     NotificationStatus = "failed"
	StatusRetrying   NotificationStatus = "retrying"
	StatusDead       NotificationStatus = "dead"
)

type Notification struct {
	ID         uuid.UUID              `json:"id"`
	Type       NotificationType       `json:"type"`
	Recipient  string                 `json:"recipient"`
	Subject    string                 `json:"subject,omitempty"`
	Body       string                 `json:"body"`
	WebhookURL string                 `json:"webhook_url,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Status     NotificationStatus     `json:"status"`
	Attempts   int                    `json:"attempts"`
	Error      string                 `json:"error,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

type CreateNotificationRequest struct {
	Type       NotificationType       `json:"type"      binding:"required"`
	Recipient  string                 `json:"recipient" binding:"required"`
	Subject    string                 `json:"subject"`
	Body       string                 `json:"body"      binding:"required"`
	WebhookURL string                 `json:"webhook_url"`
	Metadata   map[string]interface{} `json:"metadata"`
}
