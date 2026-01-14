package repository

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
)

type UserDetailsRepository interface {
	Create(ctx context.Context, details *models.UserDetails) error
	GetByUserID(ctx context.Context, userID uint) (*models.UserDetails, error)
	Update(ctx context.Context, details *models.UserDetails) error
	Delete(ctx context.Context, userID uint) error
}
