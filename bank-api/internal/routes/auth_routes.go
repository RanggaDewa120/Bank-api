package routes

import (
	"bank-api/internal/handler"
	"bank-api/internal/usecase"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(r *gin.Engine, authUC usecase.AuthUsecase) {
	authHandler := handler.NewAuthHandler(authUC)
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/logout", authHandler.Logout)
	}
}
