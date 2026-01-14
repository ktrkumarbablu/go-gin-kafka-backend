package models

import (
	"time"
)

type SecurityQuestion struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	QuestionText string    `gorm:"unique;not null" json:"question_text"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}
