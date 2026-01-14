package models

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	RoleName        string         `gorm:"unique;not null" json:"role_name"`
	RoleDescription string         `json:"role_description"`
	CreatedAt       time.Time      `json:"created_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	IsActive        bool           `gorm:"default:true" json:"is_active"`
}
