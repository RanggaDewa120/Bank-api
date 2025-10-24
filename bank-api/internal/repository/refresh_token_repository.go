package repository

import (
	"bank-api/internal/entity"

	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	Create(rt *entity.RefreshToken) error
	Delete(token string) error
	FindByToken(token string) (*entity.RefreshToken, error)
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db}
}

func (r *refreshTokenRepository) Create(rt *entity.RefreshToken) error {
	return r.db.Create(rt).Error
}

func (r *refreshTokenRepository) Delete(token string) error {
	return r.db.Where("token = ?", token).Delete(&entity.RefreshToken{}).Error
}

func (r *refreshTokenRepository) FindByToken(token string) (*entity.RefreshToken, error) {
	var rt entity.RefreshToken
	if err := r.db.Where("token = ?", token).First(&rt).Error; err != nil {
		return nil, err
	}
	return &rt, nil
}
