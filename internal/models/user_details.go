package models

import (
	"time"
)

type UserDetails struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	UserID            uint      `gorm:"unique;not null" json:"user_id"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	Address           string    `json:"address"`
	Phone             string    `json:"phone"`
	AlternativePhone  string    `json:"alternative_phone"`
	ProfilePictureURL string    `json:"profile_picture_url"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
