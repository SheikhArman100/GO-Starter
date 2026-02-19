package validation

import (
	"mime/multipart"
	"my-project/internal/model"
)

// UpdateProfileRequest defines the validation schema for updating a user profile
// @Description User profile update request
type UpdateProfileRequest struct {
	Name    string                `form:"name" validate:"omitempty,min=2,max=100" example:"John Smith" swaggertype:"string" description:"User's updated name (2-100 characters)"`
	Address string                `form:"address" validate:"omitempty,max=255" example:"123 Main St" swaggertype:"string" description:"User's address (max 255 characters)"`
	City    string                `form:"city" validate:"omitempty,max=100" example:"New York" swaggertype:"string" description:"User's city (max 100 characters)"`
	Road    string                `form:"road" validate:"omitempty,max=100" example:"Broadway" swaggertype:"string" description:"User's road/street (max 100 characters)"`
	File    *multipart.FileHeader `form:"file" validate:"omitempty" swaggertype:"string" description:"User's profile file"`
}

// AdminUpdateUserRequest defines the validation schema for admin user updates
// @Description Admin user update request
type AdminUpdateUserRequest struct {
	Email       string         `json:"email" validate:"omitempty,email,max=255" example:"john@example.com" swaggertype:"string" description:"User's email"`
	PhoneNumber string         `json:"phone_number" validate:"omitempty,max=20" example:"+1234567890" swaggertype:"string" description:"User's phone number"`
	Role        model.UserRole `json:"role" validate:"omitempty,oneof=user admin" example:"admin" swaggertype:"string" description:"User's role"`
}
