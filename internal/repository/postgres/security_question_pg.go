package postgres

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type SecurityQuestionRepositoryPG struct {
	db *gorm.DB
}

func NewSecurityQuestionRepositoryPG(db *gorm.DB) repository.SecurityQuestionRepository {
	return &SecurityQuestionRepositoryPG{db: db}
}

func (r *SecurityQuestionRepositoryPG) Create(ctx context.Context, question *models.SecurityQuestion) error {
	return r.db.WithContext(ctx).Create(question).Error
}

func (r *SecurityQuestionRepositoryPG) GetByID(ctx context.Context, id uint) (*models.SecurityQuestion, error) {
	var question models.SecurityQuestion
	err := r.db.WithContext(ctx).First(&question, id).Error
	if err != nil {
		return nil, err
	}
	return &question, nil
}

func (r *SecurityQuestionRepositoryPG) List(ctx context.Context) ([]*models.SecurityQuestion, error) {
	var questions []*models.SecurityQuestion
	err := r.db.WithContext(ctx).Find(&questions).Error
	return questions, err
}

func (r *SecurityQuestionRepositoryPG) ListActive(ctx context.Context) ([]*models.SecurityQuestion, error) {
	var questions []*models.SecurityQuestion
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&questions).Error
	return questions, err
}

func (r *SecurityQuestionRepositoryPG) Update(ctx context.Context, question *models.SecurityQuestion) error {
	return r.db.WithContext(ctx).Save(question).Error
}
