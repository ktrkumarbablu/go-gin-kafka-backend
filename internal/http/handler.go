package http

import (
	"net/http"
	"strconv"

	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	svc                 *service.JobService
	roleSvc             *service.RoleService
	userSvc             *service.UserService
	securityQuestionSvc *service.SecurityQuestionService
}

func NewHandler(svc *service.JobService, roleSvc *service.RoleService, userSvc *service.UserService, securityQuestionSvc *service.SecurityQuestionService) *Handler {
	return &Handler{
		svc:                 svc,
		roleSvc:             roleSvc,
		userSvc:             userSvc,
		securityQuestionSvc: securityQuestionSvc,
	}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	// Job routes
	r.POST("/jobs", h.SubmitJob)
	r.GET("/jobs/:id", h.GetJob)

	// Role routes
	r.POST("/roles", h.CreateRole)
	r.GET("/roles", h.ListRoles)
	r.GET("/roles/:id", h.GetRole)
	r.PUT("/roles/:id", h.UpdateRole)
	r.DELETE("/roles/:id", h.DeleteRole)

	// User routes
	r.POST("/users/register", h.RegisterUser)
	r.POST("/users/login", h.LoginUser)
	r.GET("/users", h.ListUsers)
	r.GET("/users/:id", h.GetUser)
	r.PUT("/users/:id", h.UpdateUser)
	r.DELETE("/users/:id", h.DeleteUser)
	r.PUT("/users/:id/change-password", h.ChangePassword)
	r.PUT("/users/:id/lock", h.LockUser)
	r.PUT("/users/:id/unlock", h.UnlockUser)
	r.GET("/users/:id/details", h.GetUserDetails)
	r.PUT("/users/:id/details", h.UpdateUserDetails)

	// Security Questions routes
	r.GET("/security-questions", h.ListSecurityQuestions)
	r.POST("/security-questions", h.CreateSecurityQuestion)
	r.POST("/users/:id/security-answers", h.SetSecurityAnswers)
	r.POST("/users/verify-security-answer", h.VerifySecurityAnswer)

	// Metrics
	r.GET("/metrics", gin.WrapH(h.promHandler()))
}

type SubmitJobRequest struct {
	Type    string `json:"type" binding:"required"`
	Payload string `json:"payload" binding:"required"`
}

func (h *Handler) SubmitJob(c *gin.Context) {
	ctx := c.Request.Context()

	var req SubmitJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	job, err := h.svc.SubmitJob(ctx, req.Type, req.Payload)
	if err != nil {
		// "Upon exception send response with 'Unable to process your request'"
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Unable to process your request"})
		return
	}

	c.JSON(http.StatusCreated, job)
}

func (h *Handler) GetJob(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	job, err := h.svc.GetJob(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "Job not found"})
		return
	}

	c.JSON(http.StatusOK, job)
}

func (h *Handler) promHandler() http.Handler {
	// Import prometheus promhttp handler locally to avoid cycle if needed,
	// or just return nil and handle in main.
	// We'll handle it in main or here.
	// But `promhttp` is needed.
	return promhttp.Handler()
}

// Role Handlers

type CreateRoleRequest struct {
	RoleName        string `json:"role_name" binding:"required"`
	RoleDescription string `json:"role_description"`
	IsActive        bool   `json:"is_active"`
}

func (h *Handler) CreateRole(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	role, err := h.roleSvc.CreateRole(ctx, req.RoleName, req.RoleDescription, req.IsActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to create role"})
		return
	}

	c.JSON(http.StatusCreated, role)
}

func (h *Handler) ListRoles(c *gin.Context) {
	ctx := c.Request.Context()

	roles, err := h.roleSvc.ListRoles(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to list roles"})
		return
	}

	c.JSON(http.StatusOK, roles)
}

func (h *Handler) GetRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	role, err := h.roleSvc.GetRole(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "Role not found"})
		return
	}

	c.JSON(http.StatusOK, role)
}

type UpdateRoleRequest struct {
	RoleName        string `json:"role_name" binding:"required"`
	RoleDescription string `json:"role_description"`
	IsActive        bool   `json:"is_active"`
}

func (h *Handler) UpdateRole(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	role, err := h.roleSvc.UpdateRole(ctx, uint(id), req.RoleName, req.RoleDescription, req.IsActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to update role"})
		return
	}

	c.JSON(http.StatusOK, role)
}

func (h *Handler) DeleteRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	if err := h.roleSvc.DeleteRole(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to delete role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role deleted successfully"})
}

// User Handlers

type RegisterUserRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required"`
	RoleID      uint   `json:"role_id" binding:"required"`
	DisplayName string `json:"display_name"`
	UserDetails *struct {
		FirstName        string `json:"first_name"`
		LastName         string `json:"last_name"`
		Address          string `json:"address"`
		Phone            string `json:"phone"`
		AlternativePhone string `json:"alternative_phone"`
	} `json:"user_details"`
}

func (h *Handler) RegisterUser(c *gin.Context) {
	ctx := c.Request.Context()

	var req RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	var userDetails *models.UserDetails
	if req.UserDetails != nil {
		userDetails = &models.UserDetails{
			FirstName:        req.UserDetails.FirstName,
			LastName:         req.UserDetails.LastName,
			Address:          req.UserDetails.Address,
			Phone:            req.UserDetails.Phone,
			AlternativePhone: req.UserDetails.AlternativePhone,
		}
	}

	user, err := h.userSvc.RegisterUser(ctx, req.Email, req.Password, req.RoleID, req.DisplayName, userDetails)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

type LoginUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) LoginUser(c *gin.Context) {
	ctx := c.Request.Context()

	var req LoginUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	user, err := h.userSvc.AuthenticateUser(ctx, req.Email, req.Password)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid email or password"})
		} else if err == service.ErrAccountLocked {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "Account is locked"})
		} else if err == service.ErrAccountDisabled {
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "Account is disabled"})
		} else {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to authenticate"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"user":    user,
	})
}

func (h *Handler) ListUsers(c *gin.Context) {
	ctx := c.Request.Context()

	users, err := h.userSvc.ListUsers(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to list users"})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *Handler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	user, err := h.userSvc.GetUser(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

type UpdateUserRequest struct {
	DisplayName   string `json:"display_name"`
	AccountStatus string `json:"account_status"`
}

func (h *Handler) UpdateUser(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	user, err := h.userSvc.UpdateUser(ctx, uint(id), req.DisplayName, models.AccountStatus(req.AccountStatus))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	if err := h.userSvc.DeleteUser(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *Handler) ChangePassword(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	if err := h.userSvc.ChangePassword(ctx, uint(id), req.OldPassword, req.NewPassword); err != nil {
		if err == service.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid old password"})
		} else if err == service.ErrPasswordTooShort {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "New password is too short"})
		} else {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to change password"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}

func (h *Handler) LockUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	if err := h.userSvc.LockAccount(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to lock user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User locked successfully"})
}

func (h *Handler) UnlockUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	if err := h.userSvc.UnlockAccount(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to unlock user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User unlocked successfully"})
}

func (h *Handler) GetUserDetails(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	user, err := h.userSvc.GetUser(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "User not found"})
		return
	}

	c.JSON(http.StatusOK, user.UserDetails)
}

type UpdateUserDetailsRequest struct {
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	Address           string `json:"address"`
	Phone             string `json:"phone"`
	AlternativePhone  string `json:"alternative_phone"`
	ProfilePictureURL string `json:"profile_picture_url"`
}

func (h *Handler) UpdateUserDetails(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	var req UpdateUserDetailsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	details := &models.UserDetails{
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		Address:           req.Address,
		Phone:             req.Phone,
		AlternativePhone:  req.AlternativePhone,
		ProfilePictureURL: req.ProfilePictureURL,
	}

	if err := h.userSvc.UpdateUserDetails(ctx, uint(id), details); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to update user details"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User details updated successfully"})
}

// Security Question Handlers

func (h *Handler) ListSecurityQuestions(c *gin.Context) {
	ctx := c.Request.Context()

	questions, err := h.securityQuestionSvc.ListActiveQuestions(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to list security questions"})
		return
	}

	c.JSON(http.StatusOK, questions)
}

type CreateSecurityQuestionRequest struct {
	QuestionText string `json:"question_text" binding:"required"`
}

func (h *Handler) CreateSecurityQuestion(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateSecurityQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	question, err := h.securityQuestionSvc.CreateQuestion(ctx, req.QuestionText)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to create security question"})
		return
	}

	c.JSON(http.StatusCreated, question)
}

type SetSecurityAnswersRequest struct {
	Answers []struct {
		QuestionID uint   `json:"question_id" binding:"required"`
		Answer     string `json:"answer" binding:"required"`
	} `json:"answers" binding:"required"`
}

func (h *Handler) SetSecurityAnswers(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid ID"})
		return
	}

	var req SetSecurityAnswersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	answers := make([]struct {
		QuestionID uint
		Answer     string
	}, len(req.Answers))

	for i, ans := range req.Answers {
		answers[i].QuestionID = ans.QuestionID
		answers[i].Answer = ans.Answer
	}

	if err := h.securityQuestionSvc.SetUserSecurityAnswers(ctx, uint(id), answers); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to set security answers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Security answers set successfully"})
}

type VerifySecurityAnswerRequest struct {
	UserID     uint   `json:"user_id" binding:"required"`
	QuestionID uint   `json:"question_id" binding:"required"`
	Answer     string `json:"answer" binding:"required"`
}

func (h *Handler) VerifySecurityAnswer(c *gin.Context) {
	ctx := c.Request.Context()

	var req VerifySecurityAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	isCorrect, err := h.securityQuestionSvc.VerifySecurityAnswer(ctx, req.UserID, req.QuestionID, req.Answer)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "Security answer not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"verified": isCorrect,
	})
}
