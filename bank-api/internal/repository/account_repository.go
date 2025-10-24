package repository

import (
	"bank-api/internal/entity"

	"gorm.io/gorm"
)

type AccountRepository interface {
	GetByUserID(userID uint) (*entity.Account, error)
	Update(account *entity.Account) error
	Create(account *entity.Account) error
}

type accountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{db}
}

func (r *accountRepository) GetByUserID(userID uint) (*entity.Account, error) {
	var acc entity.Account
	if err := r.db.Where("user_id = ?", userID).First(&acc).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *accountRepository) Update(account *entity.Account) error {
	return r.db.Save(account).Error
}

func (r *accountRepository) Create(account *entity.Account) error {
	return r.db.Create(account).Error
}
