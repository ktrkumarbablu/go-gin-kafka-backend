package postgres

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type UserDetailsRepositoryPG struct {
	db *gorm.DB
}

func NewUserDetailsRepositoryPG(db *gorm.DB) repository.UserDetailsRepository {
	return &UserDetailsRepositoryPG{db: db}
}

func (r *UserDetailsRepositoryPG) Create(ctx context.Context, details *models.UserDetails) error {
	return r.db.WithContext(ctx).Create(details).Error
}

func (r *UserDetailsRepositoryPG) GetByUserID(ctx context.Context, userID uint) (*models.UserDetails, error) {
	var details models.UserDetails
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&details).Error
	if err != nil {
		return nil, err
	}
	return &details, nil
}

func (r *UserDetailsRepositoryPG) Update(ctx context.Context, details *models.UserDetails) error {
	return r.db.WithContext(ctx).Save(details).Error
}

func (r *UserDetailsRepositoryPG) Delete(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&models.UserDetails{}).Error
}
