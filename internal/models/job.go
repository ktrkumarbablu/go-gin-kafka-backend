package models

import (
	"time"

	"gorm.io/gorm"
)

type JobStatus string

const (
	StatusPending    JobStatus = "PENDING"
	StatusProcessing JobStatus = "PROCESSING"
	StatusCompleted  JobStatus = "COMPLETED"
	StatusFailed     JobStatus = "FAILED"
)

type Job struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Type      string         `json:"type"`
	Payload   string         `json:"payload"`
	Status    JobStatus      `json:"status" gorm:"default:PENDING"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
