package model

import (
	"time"

	"gorm.io/gorm"
)

// Provider represents different OAuth providers
type Provider string

const (
	Google   Provider = "google"
	Facebook Provider = "facebook"
	Twitter  Provider = "twitter"
	Github   Provider = "github"
)

// SocialProfile represents a user's social media profile
// @Description User's social media profile information
type SocialProfile struct {
	ID         uint           `gorm:"primaryKey" json:"id" example:"1"`
	UserID     uint           `gorm:"not null;index:idx_user_provider,unique" json:"user_id" example:"1"`
	Provider   Provider       `gorm:"not null;index:idx_user_provider,unique" json:"provider" example:"google"`
	ProviderID string         `gorm:"not null" json:"provider_id" example:"123456789"`
	Name       string         `gorm:"size:255" json:"name" example:"John Doe"`
	PhotoURL   string         `gorm:"size:2048" json:"photo_url" example:"https://example.com/photo.jpg"`
	CreatedAt  time.Time      `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt  time.Time      `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName overrides the table name
func (SocialProfile) TableName() string {
	return "social_profiles"
}
