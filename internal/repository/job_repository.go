package repository

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
)

type JobRepository interface {
	CreateJob(ctx context.Context, job *models.Job) error
	UpdateJobStatus(ctx context.Context, id uint, status models.JobStatus) error
	GetJobByID(ctx context.Context, id uint) (*models.Job, error)
}
