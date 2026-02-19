package model

import (
	"time"
)

// UserDetail model
// @Description Additional user details and address information
type UserDetail struct {
	ID        uint      `gorm:"primaryKey" json:"id" example:"1"`
	Address   string    `gorm:"type:varchar(255)" json:"address" example:"123 Main St"`
	City      string    `gorm:"type:varchar(100)" json:"city" example:"New York"`
	Road      string    `gorm:"type:varchar(100)" json:"road" example:"Broadway"`
	UserID    uint      `gorm:"unique;not null" json:"user_id" example:"1"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`

	// Relations
	User User  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	File *File `gorm:"foreignKey:UserDetailID;constraint:OnDelete:CASCADE" json:"file,omitempty"`
}

// TableName overrides the table name for UserDetail
func (UserDetail) TableName() string {
	return "userDetails"
}
