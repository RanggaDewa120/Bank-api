package handler

import (
	"bank-api/internal/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminUC usecase.AdminUsecase
}

func NewAdminHandler(adminUC usecase.AdminUsecase) *AdminHandler {
	return &AdminHandler{adminUC}
}

//  GET /admin/users
func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	users, err := h.adminUC.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get users: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data":    users,
	})
}

//  GET /admin/transactions
func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	txs, err := h.adminUC.GetAllTransactions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get transactions: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data":    txs,
	})
}

//  DELETE /admin/users/:id
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user id",
		})
		return
	}

	if err := h.adminUC.DeleteUser(uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user deleted successfully",
	})
}
