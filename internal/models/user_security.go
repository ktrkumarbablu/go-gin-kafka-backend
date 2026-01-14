package models

import (
	"time"
)

type UserSecurity struct {
	ID                  uint       `gorm:"primaryKey" json:"id"`
	UserID              uint       `gorm:"unique;not null" json:"user_id"`
	FailedLoginAttempts int        `gorm:"default:0" json:"failed_login_attempts"`
	LockoutUntil        *time.Time `json:"lockout_until,omitempty"`
	LastLoginAt         *time.Time `json:"last_login_at,omitempty"`
	LastPasswordChange  *time.Time `json:"last_password_change,omitempty"`
	MFAEnabled          bool       `gorm:"default:false" json:"mfa_enabled"`
	MFASecret           string     `json:"-"` // Never expose MFA secret
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}
