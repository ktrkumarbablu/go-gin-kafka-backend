package http

import (
	"net/http"
	"strconv"

	"ktrkumarbablu/go-gin-kafka-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	svc *service.JobService
}

func NewHandler(svc *service.JobService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/jobs", h.SubmitJob)
	r.GET("/jobs/:id", h.GetJob)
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
