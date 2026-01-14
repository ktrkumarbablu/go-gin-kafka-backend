package postgres

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type UserRepositoryPG struct {
	db *gorm.DB
}

func NewUserRepositoryPG(db *gorm.DB) repository.UserRepository {
	return &UserRepositoryPG{db: db}
}

func (r *UserRepositoryPG) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *UserRepositoryPG) GetByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Preload("Role").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryPG) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Preload("Role").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryPG) List(ctx context.Context) ([]*models.User, error) {
	var users []*models.User
	err := r.db.WithContext(ctx).Preload("Role").Find(&users).Error
	return users, err
}

func (r *UserRepositoryPG) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *UserRepositoryPG) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.User{}, id).Error
}

func (r *UserRepositoryPG) GetWithDetails(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Role").
		Preload("UserDetails").
		Preload("UserSecurity").
		First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
