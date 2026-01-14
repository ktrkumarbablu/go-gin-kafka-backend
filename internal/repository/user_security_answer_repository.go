package repository

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
)

type UserSecurityAnswerRepository interface {
	Create(ctx context.Context, answer *models.UserSecurityAnswer) error
	GetByUserID(ctx context.Context, userID uint) ([]*models.UserSecurityAnswer, error)
	GetByUserAndQuestion(ctx context.Context, userID, questionID uint) (*models.UserSecurityAnswer, error)
	Update(ctx context.Context, answer *models.UserSecurityAnswer) error
	DeleteByUserID(ctx context.Context, userID uint) error
}
