package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hermes/internal/model"
)

type NotificationRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *NotificationRepo {
	return &NotificationRepo{db: db}
}

func (r *NotificationRepo) Create(ctx context.Context, n *model.Notification) error {
	meta, err := json.Marshal(n.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO notifications
			(id, type, recipient, subject, body, webhook_url, metadata, status, attempts, error, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		n.ID, string(n.Type), n.Recipient, n.Subject, n.Body,
		n.WebhookURL, string(meta), string(n.Status),
		n.Attempts, n.Error, n.CreatedAt, n.UpdatedAt,
	)
	return err
}

func (r *NotificationRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Notification, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, type, recipient, subject, body, webhook_url, metadata,
		       status, attempts, error, created_at, updated_at
		FROM notifications WHERE id = $1`, id)

	return scan(row)
}

func (r *NotificationRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status model.NotificationStatus, errMsg string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE notifications SET status=$2, error=$3, updated_at=$4 WHERE id=$1`,
		id, string(status), errMsg, time.Now(),
	)
	return err
}

func (r *NotificationRepo) UpdateStatusAndAttempts(ctx context.Context, id uuid.UUID, status model.NotificationStatus, attempts int, errMsg string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE notifications SET status=$2, attempts=$3, error=$4, updated_at=$5 WHERE id=$1`,
		id, string(status), attempts, errMsg, time.Now(),
	)
	return err
}

func scan(row pgx.Row) (*model.Notification, error) {
	var n model.Notification
	var metaStr string
	var nType, nStatus string

	err := row.Scan(
		&n.ID, &nType, &n.Recipient, &n.Subject, &n.Body,
		&n.WebhookURL, &metaStr, &nStatus,
		&n.Attempts, &n.Error, &n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	n.Type = model.NotificationType(nType)
	n.Status = model.NotificationStatus(nStatus)

	if metaStr != "" && metaStr != "null" {
		_ = json.Unmarshal([]byte(metaStr), &n.Metadata)
	}

	return &n, nil
}
