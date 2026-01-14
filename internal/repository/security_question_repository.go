package repository

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
)

type SecurityQuestionRepository interface {
	Create(ctx context.Context, question *models.SecurityQuestion) error
	GetByID(ctx context.Context, id uint) (*models.SecurityQuestion, error)
	List(ctx context.Context) ([]*models.SecurityQuestion, error)
	ListActive(ctx context.Context) ([]*models.SecurityQuestion, error)
	Update(ctx context.Context, question *models.SecurityQuestion) error
}
