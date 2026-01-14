package service

import (
	"context"
	"fmt"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository"
	"ktrkumarbablu/go-gin-kafka-backend/internal/utils"
)

type SecurityQuestionService struct {
	questionRepo repository.SecurityQuestionRepository
	answerRepo   repository.UserSecurityAnswerRepository
}

func NewSecurityQuestionService(
	questionRepo repository.SecurityQuestionRepository,
	answerRepo repository.UserSecurityAnswerRepository,
) *SecurityQuestionService {
	return &SecurityQuestionService{
		questionRepo: questionRepo,
		answerRepo:   answerRepo,
	}
}

// ListActiveQuestions returns all active security questions
func (s *SecurityQuestionService) ListActiveQuestions(ctx context.Context) ([]*models.SecurityQuestion, error) {
	return s.questionRepo.ListActive(ctx)
}

// CreateQuestion creates a new security question
func (s *SecurityQuestionService) CreateQuestion(ctx context.Context, questionText string) (*models.SecurityQuestion, error) {
	question := &models.SecurityQuestion{
		QuestionText: questionText,
		IsActive:     true,
	}

	if err := s.questionRepo.Create(ctx, question); err != nil {
		return nil, fmt.Errorf("failed to create security question: %w", err)
	}

	return question, nil
}

// SetUserSecurityAnswers sets security answers for a user
func (s *SecurityQuestionService) SetUserSecurityAnswers(ctx context.Context, userID uint, answers []struct {
	QuestionID uint
	Answer     string
}) error {
	// Delete existing answers
	if err := s.answerRepo.DeleteByUserID(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete existing answers: %w", err)
	}

	// Create new answers
	for _, ans := range answers {
		answerHash, err := utils.HashAnswer(ans.Answer)
		if err != nil {
			return fmt.Errorf("failed to hash answer: %w", err)
		}

		userAnswer := &models.UserSecurityAnswer{
			UserID:     userID,
			QuestionID: ans.QuestionID,
			AnswerHash: answerHash,
		}

		if err := s.answerRepo.Create(ctx, userAnswer); err != nil {
			return fmt.Errorf("failed to create security answer: %w", err)
		}
	}

	return nil
}

// VerifySecurityAnswer verifies if a user's answer to a security question is correct
func (s *SecurityQuestionService) VerifySecurityAnswer(ctx context.Context, userID, questionID uint, answer string) (bool, error) {
	userAnswer, err := s.answerRepo.GetByUserAndQuestion(ctx, userID, questionID)
	if err != nil {
		return false, fmt.Errorf("security answer not found: %w", err)
	}

	err = utils.VerifyAnswer(userAnswer.AnswerHash, answer)
	return err == nil, nil
}

// GetUserSecurityQuestions returns the security questions a user has answered
func (s *SecurityQuestionService) GetUserSecurityQuestions(ctx context.Context, userID uint) ([]*models.UserSecurityAnswer, error) {
	return s.answerRepo.GetByUserID(ctx, userID)
}
