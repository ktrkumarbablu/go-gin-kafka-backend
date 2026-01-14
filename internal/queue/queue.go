package queue

import (
	"context"
	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
)

type JobQueue interface {
	Enqueue(ctx context.Context, job *models.Job) error
	Start(ctx context.Context) error
	Stop() error
}
