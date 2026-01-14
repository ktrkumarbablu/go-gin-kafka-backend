package worker

import (
	"context"
	"log"
	"time"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"
)

type Processor struct {
	Repo repository.JobRepository
}

func NewProcessor(repo repository.JobRepository) *Processor {
	return &Processor{Repo: repo}
}

func (p *Processor) Process(ctx context.Context, job *models.Job) {
	log.Printf("Processing job ID: %d, Type: %s", job.ID, job.Type)

	// Default process time simulation
	time.Sleep(2 * time.Second)

	// Here you would have actual logic based on job.Type
	err := p.Repo.UpdateJobStatus(ctx, job.ID, models.StatusCompleted)
	if err != nil {
		log.Printf("Failed to update job status to completed: %v", err)
	} else {
		log.Printf("Job %d completed", job.ID)
	}
}
