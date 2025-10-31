package api

import (
	"net/http"
	"transfer-service-golang/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	TransferService *service.TransferService
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.POST("/transfer", h.Transfer)
}

func (h *Handler) Transfer(c *gin.Context) {
	var req service.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.TransferService.TransferFunds(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
