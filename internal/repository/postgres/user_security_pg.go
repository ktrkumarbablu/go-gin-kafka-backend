package postgres

import (
	"context"
	"time"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type UserSecurityRepositoryPG struct {
	db *gorm.DB
}

func NewUserSecurityRepositoryPG(db *gorm.DB) repository.UserSecurityRepository {
	return &UserSecurityRepositoryPG{db: db}
}

func (r *UserSecurityRepositoryPG) Create(ctx context.Context, security *models.UserSecurity) error {
	return r.db.WithContext(ctx).Create(security).Error
}

func (r *UserSecurityRepositoryPG) GetByUserID(ctx context.Context, userID uint) (*models.UserSecurity, error) {
	var security models.UserSecurity
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&security).Error
	if err != nil {
		return nil, err
	}
	return &security, nil
}

func (r *UserSecurityRepositoryPG) Update(ctx context.Context, security *models.UserSecurity) error {
	return r.db.WithContext(ctx).Save(security).Error
}

func (r *UserSecurityRepositoryPG) IncrementFailedAttempts(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Model(&models.UserSecurity{}).
		Where("user_id = ?", userID).
		UpdateColumn("failed_login_attempts", gorm.Expr("failed_login_attempts + 1")).Error
}

func (r *UserSecurityRepositoryPG) ResetFailedAttempts(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Model(&models.UserSecurity{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"failed_login_attempts": 0,
			"lockout_until":         nil,
		}).Error
}

func (r *UserSecurityRepositoryPG) SetLockout(ctx context.Context, userID uint, lockoutUntil time.Time) error {
	return r.db.WithContext(ctx).Model(&models.UserSecurity{}).
		Where("user_id = ?", userID).
		Update("lockout_until", lockoutUntil).Error
}

func (r *UserSecurityRepositoryPG) UpdateLastLogin(ctx context.Context, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.UserSecurity{}).
		Where("user_id = ?", userID).
		Update("last_login_at", now).Error
}

func (r *UserSecurityRepositoryPG) UpdateLastPasswordChange(ctx context.Context, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.UserSecurity{}).
		Where("user_id = ?", userID).
		Update("last_password_change", now).Error
}

func (r *UserSecurityRepositoryPG) IsAccountLocked(ctx context.Context, userID uint) (bool, error) {
	security, err := r.GetByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	// Check if lockout_until is set and still in the future
	if security.LockoutUntil != nil && security.LockoutUntil.After(time.Now()) {
		return true, nil
	}

	return false, nil
}
