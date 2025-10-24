package handler

import (
	"bank-api/internal/usecase"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	uc usecase.TransactionUsecase
}

func NewTransactionHandler(uc usecase.TransactionUsecase) *TransactionHandler {
	return &TransactionHandler{uc}
}


// Deposit
func (h *TransactionHandler) Deposit(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	balance, err := h.uc.Deposit(userID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deposit successful", "balance": balance})
}

// Withdraw
func (h *TransactionHandler) Withdraw(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	balance, err := h.uc.Withdraw(userID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "withdraw successful", "balance": balance})
}

// Transfer
func (h *TransactionHandler) Transfer(c *gin.Context) {
	senderID := c.MustGet("userID").(uint)

	var req struct {
		RecipientID uint    `json:"recipient_id"`
		Amount      float64 `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	senderBal, recipientBal, err := h.uc.Transfer(senderID, req.RecipientID, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":           "transfer successful",
		"sender_balance":    senderBal,
		"recipient_balance": recipientBal,
	})
}

// History
func (h *TransactionHandler) History(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	period := c.Query("period")
	startStr := c.Query("start")
	endStr := c.Query("end")

	var start, end *time.Time
	if startStr != "" && endStr != "" {
		s, _ := time.Parse("2006-01-02", startStr)
		e, _ := time.Parse("2006-01-02", endStr)
		start, end = &s, &e
	}

	list, err := h.uc.GetHistory(userID, period, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"transactions": list})
}
