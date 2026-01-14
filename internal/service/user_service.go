package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ktrkumarbablu/go-gin-kafka-backend/internal/config"
	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"
	"ktrkumarbablu/go-gin-kafka-backend/internal/utils"

	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountLocked      = errors.New("account is locked due to too many failed login attempts")
	ErrAccountDisabled    = errors.New("account is disabled")
	ErrPasswordTooShort   = errors.New("password is too short")
	ErrUserNotFound       = errors.New("user not found")
)

type UserService struct {
	userRepo         repository.UserRepository
	userDetailsRepo  repository.UserDetailsRepository
	userSecurityRepo repository.UserSecurityRepository
	cfg              *config.Config
}

func NewUserService(
	userRepo repository.UserRepository,
	userDetailsRepo repository.UserDetailsRepository,
	userSecurityRepo repository.UserSecurityRepository,
	cfg *config.Config,
) *UserService {
	return &UserService{
		userRepo:         userRepo,
		userDetailsRepo:  userDetailsRepo,
		userSecurityRepo: userSecurityRepo,
		cfg:              cfg,
	}
}

// RegisterUser creates a new user with associated details and security record
func (s *UserService) RegisterUser(ctx context.Context, email, password string, roleID uint, displayName string, userDetails *models.UserDetails) (*models.User, error) {
	// Validate password length
	if len(password) < s.cfg.PasswordMinLength {
		return nil, ErrPasswordTooShort
	}

	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", email)
	}

	// Hash password
	passwordHash, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &models.User{
		Email:         email,
		PasswordHash:  passwordHash,
		RoleID:        roleID,
		DisplayName:   displayName,
		AccountStatus: models.AccountStatusPendingVerify,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create user details if provided
	if userDetails != nil {
		userDetails.UserID = user.ID
		if err := s.userDetailsRepo.Create(ctx, userDetails); err != nil {
			return nil, fmt.Errorf("failed to create user details: %w", err)
		}
	}

	// Create user security record
	userSecurity := &models.UserSecurity{
		UserID:              user.ID,
		FailedLoginAttempts: 0,
		MFAEnabled:          false,
	}
	now := time.Now()
	userSecurity.LastPasswordChange = &now

	if err := s.userSecurityRepo.Create(ctx, userSecurity); err != nil {
		return nil, fmt.Errorf("failed to create user security: %w", err)
	}

	return user, nil
}

// AuthenticateUser validates user credentials and manages login attempts
func (s *UserService) AuthenticateUser(ctx context.Context, email, password string) (*models.User, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Check account status
	if user.AccountStatus == models.AccountStatusDisabled {
		return nil, ErrAccountDisabled
	}

	// Check if account is locked
	isLocked, err := s.userSecurityRepo.IsAccountLocked(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check account lock status: %w", err)
	}
	if isLocked {
		return nil, ErrAccountLocked
	}

	// Verify password
	err = utils.VerifyPassword(user.PasswordHash, password)
	if err != nil {
		// Increment failed attempts
		if err := s.userSecurityRepo.IncrementFailedAttempts(ctx, user.ID); err != nil {
			return nil, fmt.Errorf("failed to increment failed attempts: %w", err)
		}

		// Check if we need to lock the account
		userSecurity, _ := s.userSecurityRepo.GetByUserID(ctx, user.ID)
		if userSecurity != nil && userSecurity.FailedLoginAttempts >= s.cfg.MaxFailedLoginAttempts {
			lockoutUntil := time.Now().Add(time.Duration(s.cfg.LockoutDurationMinutes) * time.Minute)
			if err := s.userSecurityRepo.SetLockout(ctx, user.ID, lockoutUntil); err != nil {
				return nil, fmt.Errorf("failed to set lockout: %w", err)
			}
			// Update user account status to LOCKED
			user.AccountStatus = models.AccountStatusLocked
			s.userRepo.Update(ctx, user)
			return nil, ErrAccountLocked
		}

		return nil, ErrInvalidCredentials
	}

	// Successful login - reset failed attempts and update last login
	if err := s.userSecurityRepo.ResetFailedAttempts(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("failed to reset failed attempts: %w", err)
	}

	if err := s.userSecurityRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("failed to update last login: %w", err)
	}

	// If account was pending verification, activate it
	if user.AccountStatus == models.AccountStatusPendingVerify {
		user.AccountStatus = models.AccountStatusActive
		s.userRepo.Update(ctx, user)
	}

	return user, nil
}

// GetUser retrieves a user with all related data
func (s *UserService) GetUser(ctx context.Context, id uint) (*models.User, error) {
	return s.userRepo.GetWithDetails(ctx, id)
}

// ListUsers retrieves all users
func (s *UserService) ListUsers(ctx context.Context) ([]*models.User, error) {
	return s.userRepo.List(ctx)
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(ctx context.Context, id uint, displayName string, accountStatus models.AccountStatus) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user.DisplayName = displayName
	user.AccountStatus = accountStatus

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// DeleteUser soft deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id uint) error {
	return s.userRepo.Delete(ctx, id)
}

// ChangePassword changes user password
func (s *UserService) ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error {
	// Validate new password length
	if len(newPassword) < s.cfg.PasswordMinLength {
		return ErrPasswordTooShort
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Verify old password
	if err := utils.VerifyPassword(user.PasswordHash, oldPassword); err != nil {
		return ErrInvalidCredentials
	}

	// Hash new password
	newPasswordHash, err := utils.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	user.PasswordHash = newPasswordHash
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Update last password change
	if err := s.userSecurityRepo.UpdateLastPasswordChange(ctx, userID); err != nil {
		return fmt.Errorf("failed to update last password change: %w", err)
	}

	return nil
}

// LockAccount locks a user account
func (s *UserService) LockAccount(ctx context.Context, userID uint) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	user.AccountStatus = models.AccountStatusLocked
	return s.userRepo.Update(ctx, user)
}

// UnlockAccount unlocks a user account
func (s *UserService) UnlockAccount(ctx context.Context, userID uint) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	user.AccountStatus = models.AccountStatusActive
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to unlock account: %w", err)
	}

	// Reset failed attempts and lockout
	if err := s.userSecurityRepo.ResetFailedAttempts(ctx, userID); err != nil {
		return fmt.Errorf("failed to reset failed attempts: %w", err)
	}

	return nil
}

// UpdateUserDetails updates user profile details
func (s *UserService) UpdateUserDetails(ctx context.Context, userID uint, details *models.UserDetails) error {
	// Check if details exist
	existingDetails, err := s.userDetailsRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new details
			details.UserID = userID
			return s.userDetailsRepo.Create(ctx, details)
		}
		return fmt.Errorf("failed to get user details: %w", err)
	}

	// Update existing details
	existingDetails.FirstName = details.FirstName
	existingDetails.LastName = details.LastName
	existingDetails.Address = details.Address
	existingDetails.Phone = details.Phone
	existingDetails.AlternativePhone = details.AlternativePhone
	existingDetails.ProfilePictureURL = details.ProfilePictureURL

	return s.userDetailsRepo.Update(ctx, existingDetails)
}
