package repository

import (
	"context"
	"my-project/internal/model"

	"gorm.io/gorm"
)

type AuthRepository interface {
	// Refresh Token methods
	CreateRefreshToken(ctx context.Context, token *model.RefreshToken) error
	FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error)
	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteRefreshTokenByUserID(ctx context.Context, userID uint) error
	UpdateRefreshToken(ctx context.Context, token *model.RefreshToken) error

	// Social Profile methods
	CreateSocialProfile(ctx context.Context, profile *model.SocialProfile) error
	FindSocialProfile(ctx context.Context, userID uint, provider model.Provider) (*model.SocialProfile, error)
	UpdateSocialProfile(ctx context.Context, profile *model.SocialProfile) error

	WithTx(tx *gorm.DB) AuthRepository
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{
		db: db,
	}
}

func (r *authRepository) WithTx(tx *gorm.DB) AuthRepository {
	return &authRepository{
		db: tx,
	}
}

// Refresh Token implementations
func (r *authRepository) CreateRefreshToken(ctx context.Context, token *model.RefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *authRepository) FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	var refreshToken model.RefreshToken
	if err := r.db.WithContext(ctx).Where("token = ?", token).First(&refreshToken).Error; err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (r *authRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Where("token = ?", token).Delete(&model.RefreshToken{}).Error
}

func (r *authRepository) DeleteRefreshTokenByUserID(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&model.RefreshToken{}).Error
}

func (r *authRepository) UpdateRefreshToken(ctx context.Context, token *model.RefreshToken) error {
	return r.db.WithContext(ctx).Save(token).Error
}

// Social Profile implementations
func (r *authRepository) CreateSocialProfile(ctx context.Context, profile *model.SocialProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *authRepository) FindSocialProfile(ctx context.Context, userID uint, provider model.Provider) (*model.SocialProfile, error) {
	var profile model.SocialProfile
	if err := r.db.WithContext(ctx).Where("user_id = ? AND provider = ?", userID, provider).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *authRepository) UpdateSocialProfile(ctx context.Context, profile *model.SocialProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}
