package usecase

import (
	"bank-api/internal/entity"
	"bank-api/internal/repository"
	"errors"
	"time"
)

type TransactionUsecase interface {
	Deposit(userID uint, amount float64) (float64, error)
	Withdraw(userID uint, amount float64) (float64, error)
	Transfer(senderID, recipientID uint, amount float64) (float64, float64, error)
	GetHistory(userID uint, period string, start, end *time.Time) ([]entity.Transaction, error)
}

type transactionUsecase struct {
	accountRepo     repository.AccountRepository
	transactionRepo repository.TransactionRepository
}

func NewTransactionUsecase(a repository.AccountRepository, t repository.TransactionRepository) TransactionUsecase {
	return &transactionUsecase{accountRepo: a, transactionRepo: t}
}

// Deposit
func (u *transactionUsecase) Deposit(userID uint, amount float64) (float64, error) {
	if amount < 5000 {
		return 0, errors.New("minimal deposit adalah 5000")
	}

	account, err := u.accountRepo.GetByUserID(userID)
	if err != nil {
		return 0, errors.New("akun tidak ditemukan")
	}

	account.Balance += amount
	if err := u.accountRepo.Update(account); err != nil {
		return 0, err
	}

	tx := &entity.Transaction{
		UserID:    userID,
		AccountID: account.ID,
		Type:      "deposit",
		Amount:    amount,
		CreatedAt: time.Now(),
	}
	_ = u.transactionRepo.Create(tx)

	return account.Balance, nil
}

// Withdraw
func (u *transactionUsecase) Withdraw(userID uint, amount float64) (float64, error) {
	if amount < 5000 {
		return 0, errors.New("minimal withdraw adalah 5000")
	}

	account, err := u.accountRepo.GetByUserID(userID)
	if err != nil {
		return 0, errors.New("akun tidak ditemukan")
	}

	if account.Balance < amount {
		return account.Balance, errors.New("saldo tidak mencukupi")
	}

	account.Balance -= amount
	if err := u.accountRepo.Update(account); err != nil {
		return account.Balance, err
	}

	tx := &entity.Transaction{
		UserID:    userID,
		AccountID: account.ID,
		Type:      "withdraw",
		Amount:    amount,
		CreatedAt: time.Now(),
	}
	_ = u.transactionRepo.Create(tx)

	return account.Balance, nil
}

// Transfer
func (u *transactionUsecase) Transfer(senderID, recipientID uint, amount float64) (float64, float64, error) {
	if senderID == recipientID {
		return 0, 0, errors.New("tidak bisa transfer ke diri sendiri")
	}
	if amount < 5000 {
		return 0, 0, errors.New("minimal transfer adalah 5000")
	}

	senderAcc, err := u.accountRepo.GetByUserID(senderID)
	if err != nil {
		return 0, 0, errors.New("akun pengirim tidak ditemukan")
	}
	if senderAcc.Balance < amount {
		return senderAcc.Balance, 0, errors.New("saldo tidak mencukupi")
	}

	recipientAcc, err := u.accountRepo.GetByUserID(recipientID)
	if err != nil {
		return senderAcc.Balance, 0, errors.New("akun penerima tidak ditemukan")
	}

	senderAcc.Balance -= amount
	recipientAcc.Balance += amount
	_ = u.accountRepo.Update(senderAcc)
	_ = u.accountRepo.Update(recipientAcc)

	_ = u.transactionRepo.Create(&entity.Transaction{
		UserID:    senderID,
		AccountID: senderAcc.ID,
		Type:      "transfer_out",
		Amount:    amount,
		CreatedAt: time.Now(),
	})
	_ = u.transactionRepo.Create(&entity.Transaction{
		UserID:    recipientID,
		AccountID: recipientAcc.ID,
		Type:      "transfer_in",
		Amount:    amount,
		CreatedAt: time.Now(),
	})

	return senderAcc.Balance, recipientAcc.Balance, nil
}

// GetHistory dengan dukungan period=daily|weekly|monthly
func (u *transactionUsecase) GetHistory(userID uint, period string, start, end *time.Time) ([]entity.Transaction, error) {
	now := time.Now()
	switch period {
	case "daily":
		s := now.Truncate(24 * time.Hour)
		e := s.Add(24 * time.Hour)
		start, end = &s, &e
	case "weekly":
		s := now.AddDate(0, 0, -7)
		e := now
		start, end = &s, &e
	case "monthly":
		s := now.AddDate(0, -1, 0)
		e := now
		start, end = &s, &e
	}

	return u.transactionRepo.GetByUserID(userID, start, end)
}
