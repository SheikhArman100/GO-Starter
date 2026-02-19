package validation

import "mime/multipart"

// SignUpRequest defines the validation schema for sign-up
// @Description User registration request
type SignUpRequest struct {
	Name        string                `form:"name" binding:"required,max=255" example:"John Doe" swaggertype:"string" description:"User's full name"`
	Email       string                `form:"email" binding:"required,email,max=255" example:"john@example.com" swaggertype:"string" description:"User's email address"`
	PhoneNumber string                `form:"phone_number" binding:"required,max=20" example:"+1234567890" swaggertype:"string" description:"User's phone number"`
	Password    string                `form:"password" binding:"required,min=6" example:"password123" swaggertype:"string" description:"User's password (min 6 characters)"`
	Image       *multipart.FileHeader `form:"image" swaggertype:"file" description:"User's profile image"`
}

// SignInRequest defines the validation schema for sign-in
// @Description User login request
type SignInRequest struct {
	Email    string `json:"email" binding:"required,email,max=255" example:"john@example.com" swaggertype:"string" description:"User's email address"`
	Password string `json:"password" binding:"required,min=6" example:"password123" swaggertype:"string" description:"User's password (min 6 characters)"`
}

// ForgetPasswordRequest defines the validation schema for forget password
// @Description Forget password request
type ForgetPasswordRequest struct {
	Email string `json:"email" binding:"required,email,max=255" example:"john@example.com" swaggertype:"string" description:"User's email address"`
}

// ResetPasswordRequest defines the validation schema for reset password
// @Description Reset password request
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." swaggertype:"string" description:"Password reset token from email"`
	NewPassword string `json:"new_password" binding:"required,min=6" example:"newpassword123" swaggertype:"string" description:"New password (min 6 characters)"`
}

// ChangePasswordRequest defines the validation schema for change password
// @Description Change password request
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required,min=6" example:"oldpassword123" swaggertype:"string" description:"Current password"`
	NewPassword string `json:"new_password" binding:"required,min=6" example:"newpassword123" swaggertype:"string" description:"New password (min 6 characters)"`
}
