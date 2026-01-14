package postgres

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type UserSecurityAnswerRepositoryPG struct {
	db *gorm.DB
}

func NewUserSecurityAnswerRepositoryPG(db *gorm.DB) repository.UserSecurityAnswerRepository {
	return &UserSecurityAnswerRepositoryPG{db: db}
}

func (r *UserSecurityAnswerRepositoryPG) Create(ctx context.Context, answer *models.UserSecurityAnswer) error {
	return r.db.WithContext(ctx).Create(answer).Error
}

func (r *UserSecurityAnswerRepositoryPG) GetByUserID(ctx context.Context, userID uint) ([]*models.UserSecurityAnswer, error) {
	var answers []*models.UserSecurityAnswer
	err := r.db.WithContext(ctx).
		Preload("SecurityQuestion").
		Where("user_id = ?", userID).
		Find(&answers).Error
	return answers, err
}

func (r *UserSecurityAnswerRepositoryPG) GetByUserAndQuestion(ctx context.Context, userID, questionID uint) (*models.UserSecurityAnswer, error) {
	var answer models.UserSecurityAnswer
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND question_id = ?", userID, questionID).
		First(&answer).Error
	if err != nil {
		return nil, err
	}
	return &answer, nil
}

func (r *UserSecurityAnswerRepositoryPG) Update(ctx context.Context, answer *models.UserSecurityAnswer) error {
	return r.db.WithContext(ctx).Save(answer).Error
}

func (r *UserSecurityAnswerRepositoryPG) DeleteByUserID(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&models.UserSecurityAnswer{}).Error
}
