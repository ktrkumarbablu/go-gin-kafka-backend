package models

import (
	"time"
)

type UserSecurityAnswer struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	QuestionID uint      `gorm:"not null" json:"question_id"`
	AnswerHash string    `gorm:"not null" json:"-"` // Never expose answer hash
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Relationships
	SecurityQuestion SecurityQuestion `gorm:"foreignKey:QuestionID" json:"security_question,omitempty"`
}
