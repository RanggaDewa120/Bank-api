package repository

import (
	"bank-api/internal/entity"
	"time"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(tx *entity.Transaction) error
	GetByUserID(userID uint, start, end *time.Time) ([]entity.Transaction, error)
	GetAll() ([]entity.Transaction, error) 
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db}
}

func (r *transactionRepository) Create(tx *entity.Transaction) error {
	return r.db.Create(tx).Error
}

func (r *transactionRepository) GetByUserID(userID uint, start, end *time.Time) ([]entity.Transaction, error) {
	var list []entity.Transaction
	query := r.db.Where("user_id = ?", userID)

	if start != nil && end != nil {
		query = query.Where("created_at BETWEEN ? AND ?", *start, *end)
	}

	if err := query.Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *transactionRepository) GetAll() ([]entity.Transaction, error) {
	var txs []entity.Transaction
	if err := r.db.Order("created_at desc").Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}
