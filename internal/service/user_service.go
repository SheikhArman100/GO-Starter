package service

import (
	"context"
	"my-project/internal/domain"
	"my-project/internal/helper"
	"my-project/internal/model"
	"my-project/internal/repository"
	"my-project/internal/types"
	"my-project/internal/validation"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserService interface {
	GetProfile(ctx context.Context, id uint) (*model.User, error)
	UpdateProfile(ctx context.Context, id uint, req *validation.UpdateProfileRequest, uploadDir string) (*model.User, error)
	// Admin methods
	GetAllUsers(ctx context.Context, filters types.UserFilters) (*types.PagedResponse[model.User], error)
	GetUserByID(ctx context.Context, id uint) (*model.User, error)
	AdminUpdateUser(ctx context.Context, id uint, req *validation.AdminUpdateUserRequest) (*model.User, error)
	DeleteUser(ctx context.Context, id uint) error
}

type userService struct {
	repo   repository.UserRepository
	logger *zap.Logger
	db     *gorm.DB // Needed for transaction management
}

func NewUserService(repo repository.UserRepository, logger *zap.Logger, db *gorm.DB) UserService {
	return &userService{
		repo:   repo,
		logger: logger,
		db:     db,
	}
}

func (s *userService) GetProfile(ctx context.Context, id uint) (*model.User, error) {
	return s.repo.FindByID(ctx, id)
}

// UpdateProfileRequest mirrors validation.UpdateProfileRequest but decouples service from HTTP layer validation structs
// ideally, we should use a separate DTO, but for now we can reuse the validation struct or define fields here.
// To avoid circular dependency if validation imports service, we define a simple struct here or use interface{}
// For strict layering, let's define what we need.
// converting the input might be needed in handler.
// For now, let's assume the handler passes specific arguments or a struct defined in `model` or `service`.
// Since `validation` package exists, maybe we can import it?
// IF `validation` imports `service` -> Cycle.
// IF `service` imports `validation` -> OK (if validation doesn't import service).
// Let's rely on standard types for now to keep it clean.

func (s *userService) UpdateProfile(ctx context.Context, id uint, req *validation.UpdateProfileRequest, uploadDir string) (*model.User, error) {
	// Transaction
	tx := s.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create a repo instance with the transaction
	repoTx := s.repo.WithTx(tx)

	user, err := repoTx.FindByID(ctx, id)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	userUpdated := false
	if req.Name != "" && user.Name != req.Name {
		user.Name = req.Name
		userUpdated = true
	}

	if userUpdated {
		if err := repoTx.Update(ctx, user); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Ensure UserDetail exists
	if user.UserDetail == nil {
		user.UserDetail = &model.UserDetail{UserID: user.ID}
	}

	userDetailUpdated := false
	if req.Address != "" && user.UserDetail.Address != req.Address {
		user.UserDetail.Address = req.Address
		userDetailUpdated = true
	}
	if req.City != "" && user.UserDetail.City != req.City {
		user.UserDetail.City = req.City
		userDetailUpdated = true
	}
	if req.Road != "" && user.UserDetail.Road != req.Road {
		user.UserDetail.Road = req.Road
		userDetailUpdated = true
	}

	// Handle Image Upload
	if req.File != nil {
		// Validations should be done before Service call or here?
		// "IsImageFile" check
		if !helper.IsImageFile(req.File) {
			tx.Rollback()
			return nil, domain.ErrInvalidFile
		}

		uploadedFile, err := helper.UploadFileLocally(req.File, uploadDir)
		if err != nil {
			tx.Rollback()
			return nil, err
		}

		if user.UserDetail.File != nil {
			// Update existing
			user.UserDetail.File.Path = uploadedFile.WebPath
			user.UserDetail.File.DiskType = model.DiskType(uploadedFile.DiskType)
			user.UserDetail.File.OriginalName = uploadedFile.OriginalName
			user.UserDetail.File.ModifiedName = uploadedFile.ModifiedName
			user.UserDetail.File.Type = model.FileTypeImage
			// We need to save the file.
			if err := tx.Save(user.UserDetail.File).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		} else {
			// Create new
			newFile := model.File{
				UserDetailID: &user.UserDetail.ID,
				Path:         uploadedFile.WebPath,
				DiskType:     model.DiskType(uploadedFile.DiskType),
				OriginalName: uploadedFile.OriginalName,
				ModifiedName: uploadedFile.ModifiedName,
				Type:         model.FileTypeImage,
			}
			if err := tx.Create(&newFile).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
			user.UserDetail.File = &newFile
		}
		userDetailUpdated = true
	}

	if user.UserDetail.ID == 0 || userDetailUpdated {
		if err := tx.Save(user.UserDetail).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Return updated user
	return repoTx.FindByID(ctx, id)
}

func (s *userService) GetAllUsers(ctx context.Context, filters types.UserFilters) (*types.PagedResponse[model.User], error) {
	options := helper.GetDefaultPaginationOptions(filters.CommonFilters)

	filterMap := map[string]interface{}{}
	if filters.SearchTerm != nil {
		filterMap["searchTerm"] = filters.SearchTerm
	}
	if filters.Role != nil {
		filterMap["role"] = *filters.Role
	}
	if filters.IsVerified != nil {
		filterMap["is_verified"] = *filters.IsVerified
	}

	return s.repo.FindPaginated(ctx, options, filterMap)
}

func (s *userService) GetUserByID(ctx context.Context, id uint) (*model.User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *userService) AdminUpdateUser(ctx context.Context, id uint, req *validation.AdminUpdateUserRequest) (*model.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Email != "" {
		user.Email = req.Email
	}
	if req.PhoneNumber != "" {
		user.PhoneNumber = req.PhoneNumber
	}
	if req.Role != "" {
		user.Role = req.Role
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
