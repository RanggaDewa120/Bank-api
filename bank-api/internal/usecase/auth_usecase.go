package usecase

import (
	"bank-api/internal/entity"
	"bank-api/internal/repository"
	"bank-api/pkg/jwt" // ✅ gunakan helper JWT global
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Register(name, email, password string) (*entity.User, *entity.Account, error)
	Login(email, password string) (string, string, error)
	RefreshToken(refreshToken string) (string, error)
	Logout(refreshToken string) error
}

type authUsecase struct {
	userRepo         repository.UserRepository
	accountRepo      repository.AccountRepository
	refreshTokenRepo repository.RefreshTokenRepository
}

func NewAuthUsecase(
	u repository.UserRepository,
	a repository.AccountRepository,
	r repository.RefreshTokenRepository,
) AuthUsecase {
	return &authUsecase{
		userRepo:         u,
		accountRepo:      a,
		refreshTokenRepo: r,
	}
}

// ====================== REGISTER ======================
// Register user baru + buat akun otomatis
func (uc *authUsecase) Register(name, email, password string) (*entity.User, *entity.Account, error) {
	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}

	user := &entity.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     "customer",
	}

	if err := uc.userRepo.Create(user); err != nil {
		return nil, nil, err
	}

	// buat account otomatis
	account := &entity.Account{
		UserID:  user.ID,
		Balance: 0,
	}
	if err := uc.accountRepo.Create(account); err != nil {
		return nil, nil, err
	}

	return user, account, nil
}

// ====================== LOGIN ======================
func (uc *authUsecase) Login(email, password string) (string, string, error) {
	// cek user
	user, err := uc.userRepo.FindByEmail(email)
	if err != nil {
		return "", "", errors.New("invalid email or password")
	}

	// verifikasi password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("invalid email or password")
	}

	// ✅ Buat access token & refresh token lewat pkg/jwt
	accessToken, err := jwt.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}

	// simpan refresh token di DB
	rt := &entity.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	if err := uc.refreshTokenRepo.Create(rt); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// Resfresh token
func (uc *authUsecase) RefreshToken(refreshToken string) (string, error) {
	_, err := uc.refreshTokenRepo.FindByToken(refreshToken)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	claims, err := jwt.VerifyToken(refreshToken)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	newAccessToken, err := jwt.GenerateToken(claims.UserID, claims.Role)
	if err != nil {
		return "", err
	}

	return newAccessToken, nil
}

// Logout
func (uc *authUsecase) Logout(refreshToken string) error {
	return uc.refreshTokenRepo.Delete(refreshToken)
}
