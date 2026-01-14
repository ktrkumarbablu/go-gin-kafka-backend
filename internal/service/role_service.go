package service

import (
	"context"
	"fmt"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"
)

type RoleService struct {
	repo repository.RoleRepository
}

func NewRoleService(repo repository.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (s *RoleService) CreateRole(ctx context.Context, roleName, description string, isActive bool) (*models.Role, error) {
	role := &models.Role{
		RoleName:        roleName,
		RoleDescription: description,
		IsActive:        isActive,
	}

	if err := s.repo.Create(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	return role, nil
}

func (s *RoleService) GetRole(ctx context.Context, id uint) (*models.Role, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *RoleService) ListRoles(ctx context.Context) ([]*models.Role, error) {
	return s.repo.List(ctx)
}

func (s *RoleService) UpdateRole(ctx context.Context, id uint, roleName, description string, isActive bool) (*models.Role, error) {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	role.RoleName = roleName
	role.RoleDescription = description
	role.IsActive = isActive

	if err := s.repo.Update(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	return role, nil
}

func (s *RoleService) DeleteRole(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
