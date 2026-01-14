package repository

import (
	"context"
	"time"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
)

type UserSecurityRepository interface {
	Create(ctx context.Context, security *models.UserSecurity) error
	GetByUserID(ctx context.Context, userID uint) (*models.UserSecurity, error)
	Update(ctx context.Context, security *models.UserSecurity) error
	IncrementFailedAttempts(ctx context.Context, userID uint) error
	ResetFailedAttempts(ctx context.Context, userID uint) error
	SetLockout(ctx context.Context, userID uint, lockoutUntil time.Time) error
	UpdateLastLogin(ctx context.Context, userID uint) error
	UpdateLastPasswordChange(ctx context.Context, userID uint) error
	IsAccountLocked(ctx context.Context, userID uint) (bool, error)
}
