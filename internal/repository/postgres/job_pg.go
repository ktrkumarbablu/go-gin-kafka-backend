package postgres

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type JobRepositoryPG struct {
	db *gorm.DB
}

func NewJobRepositoryPG(db *gorm.DB) repository.JobRepository {
	return &JobRepositoryPG{db: db}
}

func (r *JobRepositoryPG) CreateJob(ctx context.Context, job *models.Job) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *JobRepositoryPG) UpdateJobStatus(ctx context.Context, id uint, status models.JobStatus) error {
	return r.db.WithContext(ctx).Model(&models.Job{}).Where("id = ?", id).Update("status", status).Error
}

func (r *JobRepositoryPG) GetJobByID(ctx context.Context, id uint) (*models.Job, error) {
	var job models.Job
	err := r.db.WithContext(ctx).First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}
