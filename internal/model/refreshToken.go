package model

import (
	"time"
)

// RefreshToken model
// @Description Token used for refreshing authentication tokens
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey" json:"id" example:"1"`
	Token     string    `gorm:"type:text;not null" json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	UserID    uint      `gorm:"index;not null" json:"user_id" example:"1"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	ExpiresAt time.Time `json:"expires_at" example:"2023-01-08T00:00:00Z"`

	// Relation
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

// TableName overrides the table name for RefreshToken
func (RefreshToken) TableName() string {
	return "refreshTokens"
}
