package model

import (
	"time"
)

// DiskType defines the storage type enum
type DiskType string

const (
	DiskTypeLocal DiskType = "local"
	DiskTypeS3    DiskType = "s3"
)

type FileType string

const (
	FileTypeImage FileType = "image"
	FileTypePDF   FileType = "pdf"
	FileTypeCSV   FileType = "csv"
	FileTypeOther FileType = "other"
)

// File model
// @Description File information
type File struct {
	ID           uint      `gorm:"primaryKey" json:"id" example:"1"`
	Type         FileType  `gorm:"type:varchar(20)" json:"type" example:"image"`
	DiskType     DiskType  `gorm:"type:varchar(20)" json:"disk_type" example:"local"`
	Path         string    `gorm:"type:varchar(255);not null" json:"path" example:"/upload/user/profile.jpg"`
	OriginalName string    `gorm:"type:varchar(255);not null" json:"original_name" example:"profile.jpg"`
	ModifiedName string    `gorm:"type:varchar(255);not null" json:"modified_name" example:"user_1_profile_12345.jpg"`
	CreatedAt    time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	UserDetailID *uint     `gorm:"unique" json:"user_detail_id" example:"1"`

	// Relations
	UserDetail *UserDetail `gorm:"foreignKey:UserDetailID;constraint:OnDelete:CASCADE" json:"user_detail,omitempty"`
}

// TableName overrides the table name for File
func (File) TableName() string {
	return "files"
}
