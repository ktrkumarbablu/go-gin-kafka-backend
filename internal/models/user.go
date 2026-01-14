package models

import (
	"time"

	"gorm.io/gorm"
)

type AccountStatus string

const (
	AccountStatusActive        AccountStatus = "ACTIVE"
	AccountStatusLocked        AccountStatus = "LOCKED"
	AccountStatusDisabled      AccountStatus = "DISABLED"
	AccountStatusPendingVerify AccountStatus = "PENDING_VERIFY"
)

type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Email         string         `gorm:"unique;not null" json:"email"`
	PasswordHash  string         `gorm:"not null" json:"-"` // Never expose password hash in JSON
	RoleID        uint           `gorm:"not null" json:"role_id"`
	Role          Role           `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	DisplayName   string         `json:"display_name"`
	AccountStatus AccountStatus  `gorm:"default:PENDING_VERIFY" json:"account_status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	UserDetails     *UserDetails         `gorm:"foreignKey:UserID" json:"user_details,omitempty"`
	UserSecurity    *UserSecurity        `gorm:"foreignKey:UserID" json:"user_security,omitempty"`
	SecurityAnswers []UserSecurityAnswer `gorm:"foreignKey:UserID" json:"-"`
}
