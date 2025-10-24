package routes

import (
	"bank-api/internal/handler"
	"bank-api/internal/usecase"
	"bank-api/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func AccountRoutes(r *gin.Engine, accountUC usecase.AccountUsecase, transactionUC usecase.TransactionUsecase) {
	accountHandler := handler.NewAccountHandler(accountUC)
	transactionHandler := handler.NewTransactionHandler(transactionUC)

	account := r.Group("/account", middleware.AuthMiddleware())
	{
		account.GET("/balance", accountHandler.GetBalance)
		account.POST("/deposit", accountHandler.Deposit)
		account.POST("/withdraw", accountHandler.Withdraw)

		account.POST("/transfer", transactionHandler.Transfer)
		account.GET("/history", transactionHandler.History)
	}
}
