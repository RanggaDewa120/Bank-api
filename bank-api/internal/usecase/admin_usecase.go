package usecase

import (
	"bank-api/internal/entity"
	"bank-api/internal/repository"
)

type AdminUsecase interface {
	GetAllUsers() ([]entity.User, error)
	GetAllTransactions() ([]entity.Transaction, error)
	DeleteUser(userID uint) error
}

type adminUsecase struct {
	userRepo        repository.UserRepository
	transactionRepo repository.TransactionRepository
}

func NewAdminUsecase(userRepo repository.UserRepository, transactionRepo repository.TransactionRepository) AdminUsecase {
	return &adminUsecase{userRepo, transactionRepo}
}

func (u *adminUsecase) GetAllUsers() ([]entity.User, error) {
	return u.userRepo.GetAll()
}

func (u *adminUsecase) GetAllTransactions() ([]entity.Transaction, error) {
	return u.transactionRepo.GetAll()
}

func (u *adminUsecase) DeleteUser(userID uint) error {
	return u.userRepo.Delete(userID)
}
