package postgres

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"

	"gorm.io/gorm"
)

type RoleRepositoryPG struct {
	db *gorm.DB
}

func NewRoleRepositoryPG(db *gorm.DB) repository.RoleRepository {
	return &RoleRepositoryPG{db: db}
}

func (r *RoleRepositoryPG) Create(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *RoleRepositoryPG) GetByID(ctx context.Context, id uint) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepositoryPG) GetByName(ctx context.Context, name string) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).Where("role_name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepositoryPG) List(ctx context.Context) ([]*models.Role, error) {
	var roles []*models.Role
	err := r.db.WithContext(ctx).Find(&roles).Error
	return roles, err
}

func (r *RoleRepositoryPG) Update(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *RoleRepositoryPG) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Role{}, id).Error
}
