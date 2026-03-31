package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"hermes/internal/model"
	"hermes/internal/queue"
	"hermes/internal/repository"
)

type Handler struct {
	repo *repository.NotificationRepo
	q    *queue.RabbitMQ
}

func NewHandler(repo *repository.NotificationRepo, q *queue.RabbitMQ) *Handler {
	return &Handler{repo: repo, q: q}
}

func (h *Handler) CreateNotification(c *gin.Context) {
	var req model.CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	n := &model.Notification{
		ID:         uuid.New(),
		Type:       req.Type,
		Recipient:  req.Recipient,
		Subject:    req.Subject,
		Body:       req.Body,
		WebhookURL: req.WebhookURL,
		Metadata:   req.Metadata,
		Status:     model.StatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := h.repo.Create(c.Request.Context(), n); err != nil {
		log.Printf("[api] ERROR create notification: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save notification"})
		return
	}

	if err := h.q.Publish(context.Background(), n, queue.PendingKey); err != nil {
		log.Printf("[api] ERROR publish notification %s: %v", n.ID, err)
		_ = h.repo.UpdateStatus(c.Request.Context(), n.ID, model.StatusFailed, err.Error())
		n.Status = model.StatusFailed
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to queue notification", "id": n.ID})
		return
	}

	c.JSON(http.StatusCreated, n)
}

func (h *Handler) GetNotification(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	n, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification not found"})
		return
	}

	c.JSON(http.StatusOK, n)
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
