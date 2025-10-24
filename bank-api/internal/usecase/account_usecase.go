package usecase

import (
	"bank-api/internal/repository"
	"errors"
)

type AccountUsecase interface {
	GetBalance(userID uint) (float64, error)
	Deposit(userID uint, amount float64) error
	Withdraw(userID uint, amount float64) error
}

type accountUsecase struct {
	accountRepo repository.AccountRepository
	userRepo    repository.UserRepository
}

func NewAccountUsecase(accountRepo repository.AccountRepository, userRepo repository.UserRepository) AccountUsecase {
	return &accountUsecase{
		accountRepo: accountRepo,
		userRepo:    userRepo,
	}
}

// GetBalance -> ambil saldo user
func (uc *accountUsecase) GetBalance(userID uint) (float64, error) {
	acc, err := uc.accountRepo.GetByUserID(userID)
	if err != nil {
		return 0, err
	}
	return acc.Balance, nil
}

// Deposit -> tambah saldo
func (uc *accountUsecase) Deposit(userID uint, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	acc, err := uc.accountRepo.GetByUserID(userID)
	if err != nil {
		return err
	}
	acc.Balance += amount
	return uc.accountRepo.Update(acc)
}

// Withdraw -> kurangi saldo
func (uc *accountUsecase) Withdraw(userID uint, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	acc, err := uc.accountRepo.GetByUserID(userID)
	if err != nil {
		return err
	}

	if acc.Balance < amount {
		return errors.New("insufficient balance")
	}

	acc.Balance -= amount
	return uc.accountRepo.Update(acc)
}
