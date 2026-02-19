package service

import (
	"context"
	"errors"
	"fmt"
	"my-project/internal/config"
	"my-project/internal/domain"
	"my-project/internal/helper"
	"my-project/internal/model"
	"my-project/internal/oauth"
	"my-project/internal/repository"
	"my-project/internal/validation"
	"path/filepath"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	SignUp(ctx context.Context, req *validation.SignUpRequest) (*model.User, error)
	VerifyEmail(ctx context.Context, token string) (*model.User, error)
	SignIn(ctx context.Context, req *validation.SignInRequest) (string, string, int64, error)
	UpdateToken(ctx context.Context, refreshToken string) (string, string, int64, int64, error)
	SignOut(ctx context.Context, refreshToken string) error
	UserDetails(ctx context.Context, refreshToken string) (uint, string, string, error)
	GoogleSignInURL() (string, string)
	GoogleCallback(ctx context.Context, state, code, cookieState string) (string, string, int64, int64, *model.User, error)
	ForgetPassword(ctx context.Context, req *validation.ForgetPasswordRequest) error
	ResetPassword(ctx context.Context, req *validation.ResetPasswordRequest) error
	ChangePassword(ctx context.Context, userID uint, req *validation.ChangePasswordRequest) error
}

type authService struct {
	userRepo repository.UserRepository
	authRepo repository.AuthRepository
	logger   *zap.Logger
	db       *gorm.DB
	config   *config.Config
}

func NewAuthService(
	userRepo repository.UserRepository,
	authRepo repository.AuthRepository,
	logger *zap.Logger,
	db *gorm.DB,
	cfg *config.Config,
) AuthService {
	return &authService{
		userRepo: userRepo,
		authRepo: authRepo,
		logger:   logger,
		db:       db,
		config:   cfg,
	}
}

func (s *authService) SignUp(ctx context.Context, req *validation.SignUpRequest) (*model.User, error) {
	// Check for existing user
	existingUser, _ := s.userRepo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, domain.ErrEmailConflict
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Use Transaction for User and potentially File/UserDetail
	tx := s.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer tx.Rollback()

	user := &model.User{
		Name:        req.Name,
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
		Password:    string(hashedPassword),
	}

	// Use repository with transaction
	userRepoTx := s.userRepo.WithTx(tx)
	if err := userRepoTx.Create(ctx, user); err != nil {
		return nil, err
	}

	// Handle Image Upload if provided
	if req.Image != nil {
		if !helper.IsImageFile(req.Image) {
			return nil, domain.ErrInvalidFile
		}

		uploadDir := filepath.Join(".", "upload", "user")
		uploadedFile, err := helper.UploadFileLocally(req.Image, uploadDir)
		if err != nil {
			return nil, err
		}

		// Create UserDetail and File record
		userDetail := &model.UserDetail{
			UserID: user.ID,
		}
		if err := tx.Create(userDetail).Error; err != nil {
			return nil, err
		}

		file := &model.File{
			UserDetailID: &userDetail.ID,
			Type:         model.FileTypeImage,
			DiskType:     model.DiskType(uploadedFile.DiskType),
			Path:         uploadedFile.WebPath,
			OriginalName: uploadedFile.OriginalName,
			ModifiedName: uploadedFile.ModifiedName,
		}
		if err := tx.Create(file).Error; err != nil {
			return nil, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Generate verification token (outside transaction as it doesn't affect DB)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Second * time.Duration(s.config.JWT.EmailVerifyExpiresIn)).Unix(),
	}).SignedString([]byte(s.config.JWT.EmailVerifySecret))
	if err != nil {
		return nil, err
	}

	// Send email
	emailBody := fmt.Sprintf(`
		<div>
			<p>Hi, %s</p>
			<p>Welcome to E-Commerce! Please verify your email address by clicking the link below:</p>
			<p>
				<a href="%s/auth/verify-email?token=%s">
					Verify Email
				</a>
			</p>
			<p>This link will expire soon.</p>
			<p>If you didn't create this account, you can ignore this email.</p>
			<p>Thank you, <br> E-Commerce</p>
		</div>`,
		user.Name, s.config.App.AdminClientURL, token)

	if err := helper.SendEmail(s.config.SMTP, user.Email, emailBody, "Verify Your Email"); err != nil {
		s.logger.Error("Failed to send verification email", zap.Error(err))
	}

	return user, nil
}

func (s *authService) VerifyEmail(ctx context.Context, token string) (*model.User, error) {
	claims := jwt.MapClaims{}
	t, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWT.EmailVerifySecret), nil
	})
	if err != nil || !t.Valid {
		return nil, domain.ErrInvalidToken
	}

	idFloat, ok := claims["id"].(float64)
	if !ok {
		return nil, errors.New("invalid token payload")
	}
	userID := uint(idFloat)

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.IsVerified = true
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) SignIn(ctx context.Context, req *validation.SignInRequest) (string, string, int64, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return "", "", 0, domain.ErrInvalidCredentials
	}

	if !user.IsVerified {
		return "", "", 0, domain.ErrUnverifiedEmail
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", "", 0, domain.ErrInvalidCredentials
	}

	return s.generateTokens(ctx, user)
}

func (s *authService) generateTokens(ctx context.Context, user *model.User) (string, string, int64, error) {
	// Access Token
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Second * time.Duration(s.config.JWT.AccessTokenExpiresIn)).Unix(),
	}).SignedString([]byte(s.config.JWT.AccessTokenSecret))
	if err != nil {
		return "", "", 0, err
	}

	// Refresh Token
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Second * time.Duration(s.config.JWT.RefreshTokenExpiresIn)).Unix(),
	}).SignedString([]byte(s.config.JWT.RefreshTokenSecret))
	if err != nil {
		return "", "", 0, err
	}

	// Save Refresh Token
	refreshTokenRecord := &model.RefreshToken{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(time.Second * time.Duration(s.config.JWT.RefreshTokenExpiresIn)),
	}
	if err := s.authRepo.CreateRefreshToken(ctx, refreshTokenRecord); err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, int64(s.config.JWT.RefreshTokenExpiresIn), nil
}

func (s *authService) UpdateToken(ctx context.Context, refreshToken string) (string, string, int64, int64, error) {
	claims := jwt.MapClaims{}
	t, err := jwt.ParseWithClaims(refreshToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWT.RefreshTokenSecret), nil
	})
	if err != nil || !t.Valid {
		return "", "", 0, 0, domain.ErrInvalidToken
	}

	idFloat, ok := claims["id"].(float64)
	if !ok {
		return "", "", 0, 0, errors.New("invalid token payload")
	}
	userID := uint(idFloat)

	storedToken, err := s.authRepo.FindRefreshToken(ctx, refreshToken)
	if err != nil || storedToken.UserID != userID {
		return "", "", 0, 0, domain.ErrInvalidToken
	}

	if storedToken.ExpiresAt.Before(time.Now()) {
		return "", "", 0, 0, errors.New("invalid or expired refresh token")
	}

	// Generate new tokens
	email := claims["email"].(string)
	role := claims["role"].(string)
	user := &model.User{ID: userID, Email: email, Role: model.UserRole(role)}

	accessToken, newRefreshToken, _, err := s.generateTokens(ctx, user)
	if err != nil {
		return "", "", 0, 0, err
	}

	// Delete old token
	s.authRepo.DeleteRefreshToken(ctx, refreshToken)

	return accessToken, newRefreshToken, int64(s.config.JWT.AccessTokenExpiresIn), int64(s.config.JWT.RefreshTokenExpiresIn), nil
}

func (s *authService) SignOut(ctx context.Context, refreshToken string) error {
	return s.authRepo.DeleteRefreshToken(ctx, refreshToken)
}

func (s *authService) UserDetails(ctx context.Context, refreshToken string) (uint, string, string, error) {
	claims := jwt.MapClaims{}
	t, err := jwt.ParseWithClaims(refreshToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWT.RefreshTokenSecret), nil
	})
	if err != nil || !t.Valid {
		return 0, "", "", domain.ErrInvalidToken
	}

	userID := uint(claims["id"].(float64))
	role := claims["role"].(string)
	email := claims["email"].(string)

	return userID, role, email, nil
}

func (s *authService) GoogleSignInURL() (string, string) {
	state := helper.GenerateRandomString(32)
	googleConfig := oauth.GoogleOAuthConfig(s.config.OAuth)
	url := googleConfig.AuthCodeURL(state)
	return url, state
}

func (s *authService) GoogleCallback(ctx context.Context, state, code, cookieState string) (string, string, int64, int64, *model.User, error) {
	if state != cookieState {
		return "", "", 0, 0, nil, domain.ErrInvalidToken
	}

	googleConfig := oauth.GoogleOAuthConfig(s.config.OAuth)
	token, err := googleConfig.Exchange(ctx, code)
	if err != nil {
		return "", "", 0, 0, nil, err
	}

	googleUser, err := oauth.GetGoogleUser(token.AccessToken)
	if err != nil {
		return "", "", 0, 0, nil, err
	}

	// Transaction
	tx := s.db.WithContext(ctx).Begin()
	defer tx.Rollback() // Rollback if not committed

	userRepoTx := s.userRepo.WithTx(tx)
	authRepoTx := s.authRepo.WithTx(tx)

	var user *model.User
	user, err = userRepoTx.FindByEmail(ctx, googleUser.Email)
	if err != nil {
		// Create new user
		password := helper.GenerateRandomString(12)
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		user = &model.User{
			Name:       googleUser.Name,
			Email:      googleUser.Email,
			Password:   string(hashedPassword),
			IsVerified: true,
			Role:       "user",
		}
		if err := userRepoTx.Create(ctx, user); err != nil {
			return "", "", 0, 0, nil, err
		}

		// Send password email
		emailBody := fmt.Sprintf(`
			<div>
				<p>Hi, %s</p>
				<p>Welcome to E-Commerce! Your account has been created with Google Sign-In.</p>
				<p>Your temporary password is: <strong>%s</strong></p>
				<p>Please change your password after signing in for security.</p>
				<p>Thank you, <br> E-Commerce</p>
			</div>`,
			user.Name, password)
		go helper.SendEmail(s.config.SMTP, user.Email, emailBody, "Your E-Commerce Account Password")
	}

	// Handle Social Profile
	profile, err := authRepoTx.FindSocialProfile(ctx, user.ID, model.Google)
	if err != nil {
		profile = &model.SocialProfile{
			UserID:     user.ID,
			Provider:   model.Google,
			ProviderID: googleUser.ID,
			Name:       googleUser.Name,
			PhotoURL:   googleUser.Picture,
		}
		if err := authRepoTx.CreateSocialProfile(ctx, profile); err != nil {
			return "", "", 0, 0, nil, err
		}
	} else {
		profile.Name = googleUser.Name
		profile.PhotoURL = googleUser.Picture
		if err := authRepoTx.UpdateSocialProfile(ctx, profile); err != nil {
			return "", "", 0, 0, nil, err
		}
	}

	// Generate Tokens
	accessToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Second * time.Duration(s.config.JWT.AccessTokenExpiresIn)).Unix(),
	}).SignedString([]byte(s.config.JWT.AccessTokenSecret))

	refreshToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Second * time.Duration(s.config.JWT.RefreshTokenExpiresIn)).Unix(),
	}).SignedString([]byte(s.config.JWT.RefreshTokenSecret))

	refreshTokenRecord := &model.RefreshToken{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(time.Second * time.Duration(s.config.JWT.RefreshTokenExpiresIn)),
	}

	if err := authRepoTx.CreateRefreshToken(ctx, refreshTokenRecord); err != nil {
		return "", "", 0, 0, nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return "", "", 0, 0, nil, err
	}

	return accessToken, refreshToken, int64(s.config.JWT.AccessTokenExpiresIn), int64(s.config.JWT.RefreshTokenExpiresIn), user, nil
}

// ForgetPassword sends a password reset email with a token
func (s *authService) ForgetPassword(ctx context.Context, req *validation.ForgetPasswordRequest) error {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return domain.ErrUserNotFound
	}

	// Generate forget password token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"email": user.Email,
		"exp":   time.Now().Add(time.Second * time.Duration(s.config.JWT.ForgetPasswordExpiresIn)).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.config.JWT.ForgetPasswordSecret))
	if err != nil {
		return err
	}

	// Send password reset email
	resetLink := fmt.Sprintf("%s/auth/reset-password?token=%s", s.config.App.AdminClientURL, tokenString)
	subject := "Password Reset Request"
	body := fmt.Sprintf(`
		<h1>Password Reset</h1>
		<p>You requested a password reset. Please click the link below to reset your password:</p>
		<a href="%s">Reset Password</a>
		<p>If you did not request this, please ignore this email.</p>
		<p>This link will expire in 15 minutes.</p>
	`, resetLink)

	if err := helper.SendEmail(s.config.SMTP, user.Email, body, subject); err != nil {
		s.logger.Error("Failed to send password reset email",
			zap.Error(err),
			zap.String("email", user.Email),
		)
		return fmt.Errorf("failed to send password reset email: %v", err)
	}

	s.logger.Info("Password reset email sent",
		zap.String("email", user.Email),
		zap.String("reset_link", resetLink),
	)

	return nil
}

// ResetPassword resets the user's password using a valid token
func (s *authService) ResetPassword(ctx context.Context, req *validation.ResetPasswordRequest) error {
	// Parse and validate token
	parsedToken, err := jwt.Parse(req.Token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWT.ForgetPasswordSecret), nil
	})

	if err != nil || !parsedToken.Valid {
		return domain.ErrInvalidToken
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return domain.ErrInvalidToken
	}

	email, ok := claims["email"].(string)
	if !ok {
		return domain.ErrInvalidToken
	}

	// Find user
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return domain.ErrUserNotFound
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password and verify email
	user.Password = string(hashedPassword)
	user.IsVerified = true

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	s.logger.Info("Password reset successful",
		zap.String("email", user.Email),
		zap.Uint("user_id", user.ID),
	)

	return nil
}

// ChangePassword changes the password for an authenticated user
func (s *authService) ChangePassword(ctx context.Context, userID uint, req *validation.ChangePasswordRequest) error {
	// Find user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return domain.ErrUserNotFound
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return domain.ErrIncorrectPassword
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password and verify email
	user.Password = string(hashedPassword)
	user.IsVerified = true

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	s.logger.Info("Password changed successfully",
		zap.String("email", user.Email),
		zap.Uint("user_id", user.ID),
	)

	return nil
}
