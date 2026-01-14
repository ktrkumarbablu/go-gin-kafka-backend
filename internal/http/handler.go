package http

import (
	"net/http"
	"strconv"

	"ktrkumarbablu/go-gin-kafka-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	svc     *service.JobService
	roleSvc *service.RoleService
}

func NewHandler(svc *service.JobService, roleSvc *service.RoleService) *Handler {
	return &Handler{svc: svc, roleSvc: roleSvc}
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
