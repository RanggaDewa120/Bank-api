package routes

import (
	"bank-api/internal/handler"
	"bank-api/internal/usecase"
	"bank-api/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func AdminRoutes(r *gin.Engine, adminUC usecase.AdminUsecase) {
	adminHandler := handler.NewAdminHandler(adminUC)

	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminOnly()) 
	{
		admin.GET("/users", adminHandler.GetAllUsers)
		admin.GET("/transactions", adminHandler.GetAllTransactions)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)
	}
}
