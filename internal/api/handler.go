package api

import (
	"net/http"
	"strconv"
	"transfer-service-golang/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	TransferService *service.TransferService
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.POST("/transfers", h.Transfer)
	router.GET("/transfers/outgoing/:account_id", h.GetOutgoingTransfers)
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

func (h *Handler) GetOutgoingTransfers(c *gin.Context) {
	accountIDStr := c.Param("account_id")
	accountID, err := strconv.ParseUint(accountIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account ID"})
		return
	}

	transfers, err := h.TransferService.Repo.GetOutgoingTransfers(uint(accountID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transfers)
}
