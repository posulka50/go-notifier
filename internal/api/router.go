package api

import "github.com/gin-gonic/gin"

func NewRouter(h *Handler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", h.Health)
	r.POST("/notifications", h.CreateNotification)
	r.GET("/notifications/:id", h.GetNotification)

	return r
}
