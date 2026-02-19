package model

import (
	"time"

	"gorm.io/gorm"
)

// UserRole defines the role enum
// @Description User role type
type UserRole string

const (
	RoleUser  UserRole = "user"  // Regular user
	RoleAdmin UserRole = "admin" // Administrator
)

// User model
// @Description User account information
type User struct {
	ID          uint           `gorm:"primaryKey" json:"id" example:"1"`
	Name        string         `gorm:"type:varchar(255)" json:"name" example:"John Doe"`
	Email       string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email" example:"john@example.com"`
	PhoneNumber string         `gorm:"type:varchar(20);index" json:"phone_number" example:"+1234567890"`
	Password    string         `gorm:"type:varchar(255);not null" json:"-"` // Hashed password
	IsVerified  bool           `gorm:"default:false" json:"is_verified" example:"true"`
	Role        UserRole       `gorm:"type:varchar(20);default:user" json:"role" example:"user"`
	CreatedAt   time.Time      `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   time.Time      `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at" swaggertype:"string"`

	// Relations
	UserDetail     *UserDetail     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user_detail,omitempty"`
	RefreshTokens  []RefreshToken  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"refresh_tokens,omitempty"`
	SocialProfiles []SocialProfile `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"social_profiles,omitempty"`
}

// TableName overrides the table name for User
func (User) TableName() string {
	return "users"
}
