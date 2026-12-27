package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/AyushRaj-10/devdeploy/Server/internal/repositories"
	"github.com/AyushRaj-10/devdeploy/Server/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// APIResponse is the standard JSON envelope for all API responses.
type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// ProjectHandler handles HTTP requests for project management.
type ProjectHandler struct {
	service *services.ProjectService
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(service *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

// CreateProject handles POST /api/v1/projects.
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var input services.CreateProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	project, err := h.service.CreateProject(c.Request.Context(), input)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	respondSuccess(c, http.StatusCreated, "Project created successfully", project)
}

// GetAllProjects handles GET /api/v1/projects.
func (h *ProjectHandler) GetAllProjects(c *gin.Context) {
	page := services.DefaultPage
	if rawPage := c.Query("page"); rawPage != "" {
		parsed, err := strconv.Atoi(rawPage)
		if err != nil || parsed < 1 {
			respondError(c, http.StatusBadRequest, "Invalid page parameter")
			return
		}
		page = parsed
	}

	limit := services.DefaultLimit
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 {
			respondError(c, http.StatusBadRequest, "Invalid limit parameter")
			return
		}
		limit = parsed
	}

	result, err := h.service.GetAllProjects(c.Request.Context(), page, limit)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	respondSuccess(c, http.StatusOK, "Projects retrieved successfully", result)
}

// GetProjectByID handles GET /api/v1/projects/:id.
func (h *ProjectHandler) GetProjectByID(c *gin.Context) {
	id, err := parseProjectID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid project ID")
		return
	}

	project, err := h.service.GetProjectByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	respondSuccess(c, http.StatusOK, "Project retrieved successfully", project)
}

// UpdateProject handles PUT /api/v1/projects/:id.
func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	id, err := parseProjectID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid project ID")
		return
	}

	var input services.UpdateProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	project, err := h.service.UpdateProject(c.Request.Context(), id, input)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	respondSuccess(c, http.StatusOK, "Project updated successfully", project)
}

// DeleteProject handles DELETE /api/v1/projects/:id.
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	id, err := parseProjectID(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid project ID")
		return
	}

	if err := h.service.DeleteProject(c.Request.Context(), id); err != nil {
		handleServiceError(c, err)
		return
	}

	respondSuccess(c, http.StatusOK, "Project deleted successfully", nil)
}

func parseProjectID(rawID string) (uuid.UUID, error) {
	return uuid.Parse(rawID)
}

func handleServiceError(c *gin.Context, err error) {
	switch {
	case services.IsValidationError(err):
		respondError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, repositories.ErrProjectNotFound):
		respondError(c, http.StatusNotFound, "Project not found")
	default:
		respondError(c, http.StatusInternalServerError, "Internal server error")
	}
}

func respondSuccess(c *gin.Context, status int, message string, data any) {
	c.JSON(status, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, APIResponse{
		Success: false,
		Message: message,
	})
}
