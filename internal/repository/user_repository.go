package repository

import (
	"context"
	"my-project/internal/helper"
	"my-project/internal/model"
	"my-project/internal/types"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindPaginated(ctx context.Context, options helper.PaginationOptions, filters map[string]interface{}) (*types.PagedResponse[model.User], error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id uint) error
	WithTx(tx *gorm.DB) UserRepository
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) WithTx(tx *gorm.DB) UserRepository {
	return &userRepository{
		db: tx,
	}
}

func (r *userRepository) FindPaginated(ctx context.Context, options helper.PaginationOptions, filters map[string]interface{}) (*types.PagedResponse[model.User], error) {
	// Add Preload for UserDetail and File as needed
	dbWithPreload := r.db.WithContext(ctx).Preload("UserDetail").Preload("UserDetail.File")

	return helper.GetPaginatedResults[model.User](
		dbWithPreload,
		options,
		filters,
		types.UserSearchFields,
	)
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	// Preload necessary associations
	if err := r.db.WithContext(ctx).Preload("UserDetail").Preload("UserDetail.File").Preload("SocialProfiles").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	// For full updates or specific fields, GORM's Save or Updates can be used.
	// Save is used here for simplicity as it handles both create and update based on primary key.
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}
