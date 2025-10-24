package main

import (
	"bank-api/internal/entity"
	"bank-api/internal/repository"
	"bank-api/internal/routes"
	"bank-api/internal/usecase"
	"bank-api/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()
	database.DB.AutoMigrate(
		&entity.User{},
		&entity.Account{},
		&entity.Transaction{},
		&entity.RefreshToken{},
	)

	// repository 
	userRepo := repository.NewUserRepository(database.DB)
	accountRepo := repository.NewAccountRepository(database.DB)
	transactionRepo := repository.NewTransactionRepository(database.DB)
	refreshTokenRepo := repository.NewRefreshTokenRepository(database.DB)

	// usecase 
	authUC := usecase.NewAuthUsecase(userRepo, accountRepo, refreshTokenRepo)
	accountUC := usecase.NewAccountUsecase(accountRepo, userRepo)
	transactionUC := usecase.NewTransactionUsecase(accountRepo, transactionRepo)
	adminUC := usecase.NewAdminUsecase(userRepo, transactionRepo)

	r := gin.Default()

	// routes 
	routes.AuthRoutes(r, authUC)
	routes.AccountRoutes(r, accountUC, transactionUC)
	routes.AdminRoutes(r, adminUC)

	r.Run(":8080")
}
