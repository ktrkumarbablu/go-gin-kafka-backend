package service

import (
	"context"
	"fmt"
	"log"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/queue"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"
)

type JobService struct {
	repo repository.JobRepository
	q    queue.JobQueue
}

func NewJobService(repo repository.JobRepository, q queue.JobQueue) *JobService {
	return &JobService{
		repo: repo,
		q:    q,
	}
}

func (s *JobService) SubmitJob(ctx context.Context, jobType, payload string) (*models.Job, error) {
	// 1. Create Job in DB (PENDING)
	job := &models.Job{
		Type:    jobType,
		Payload: payload,
		Status:  models.StatusPending,
	}

	if err := s.repo.CreateJob(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save job to db: %w", err)
	}

	// 2. Enqueue
	if err := s.q.Enqueue(ctx, job); err != nil {
		// If enqueue fails, update Status to FAILED?
		// Or keep it PENDING for retry?
		// Prompt says: "request come to save queue meta data in postgres after process successfully or excpetion send response with 'Unable to process your request' and save in posgres database with failed."
		// So if enqueue fails, set to Failed.
		_ = s.repo.UpdateJobStatus(ctx, job.ID, models.StatusFailed)
		return nil, fmt.Errorf("unable to process your request (enqueue failed): %w", err)
	}

	log.Printf("Job %d submitted successfully", job.ID)
	return job, nil
}

func (s *JobService) GetJob(ctx context.Context, id uint) (*models.Job, error) {
	return s.repo.GetJobByID(ctx, id)
}
