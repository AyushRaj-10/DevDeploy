package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/AyushRaj-10/devdeploy/Server/internal/models"
	"github.com/AyushRaj-10/devdeploy/Server/internal/repositories"
	"github.com/google/uuid"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

// ValidationError represents an input or business-rule validation failure.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// IsValidationError reports whether err is a ValidationError.
func IsValidationError(err error) bool {
	var vErr *ValidationError
	return errors.As(err, &vErr)
}

// CreateProjectInput holds fields for creating a project.
type CreateProjectInput struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	RepositoryURL string `json:"repository_url"`
	DefaultBranch string `json:"default_branch"`
	Status        string `json:"status"`
}

// UpdateProjectInput holds fields for updating an existing project.
type UpdateProjectInput struct {
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	RepositoryURL *string `json:"repository_url"`
	DefaultBranch *string `json:"default_branch"`
	Status        *string `json:"status"`
}

// PaginationMeta describes pagination details for list responses.
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// ProjectListResult holds a paginated list of projects.
type ProjectListResult struct {
	Projects   []models.Project `json:"projects"`
	Pagination PaginationMeta   `json:"pagination"`
}

// ProjectService handles business logic for projects.
type ProjectService struct {
	repo repositories.ProjectRepository
}

// NewProjectService creates a new ProjectService.
func NewProjectService(repo repositories.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

// CreateProject validates input and creates a new project.
func (s *ProjectService) CreateProject(ctx context.Context, input CreateProjectInput) (*models.Project, error) {
	project := &models.Project{
		ID:            uuid.New(),
		Name:          input.Name,
		Description:   input.Description,
		RepositoryURL: input.RepositoryURL,
		DefaultBranch: input.DefaultBranch,
		Status:        input.Status,
	}

	project.ApplyDefaults()
	if err := project.Validate(); err != nil {
		return nil, &ValidationError{Message: err.Error()}
	}

	if err := s.repo.CreateProject(ctx, project); err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}

	return project, nil
}

// GetAllProjects retrieves a paginated list of projects.
func (s *ProjectService) GetAllProjects(ctx context.Context, page, limit int) (*ProjectListResult, error) {
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	projects, total, err := s.repo.GetAllProjects(ctx, page, limit)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	if projects == nil {
		projects = []models.Project{}
	}

	var totalPages int64
	if total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	return &ProjectListResult{
		Projects: projects,
		Pagination: PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetProjectByID retrieves a single project by its UUID.
func (s *ProjectService) GetProjectByID(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	project, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return project, nil
}

// UpdateProject validates updates and persists changes to an existing project.
func (s *ProjectService) UpdateProject(ctx context.Context, id uuid.UUID, input UpdateProjectInput) (*models.Project, error) {
	project, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		project.Name = *input.Name
	}
	if input.Description != nil {
		project.Description = *input.Description
	}
	if input.RepositoryURL != nil {
		project.RepositoryURL = *input.RepositoryURL
	}
	if input.DefaultBranch != nil {
		project.DefaultBranch = strings.TrimSpace(*input.DefaultBranch)
	}
	if input.Status != nil {
		status := strings.TrimSpace(*input.Status)
		if status == "" {
			return nil, &ValidationError{Message: "status cannot be empty"}
		}
		project.Status = status
	}

	project.ApplyDefaults()
	if err := project.Validate(); err != nil {
		return nil, &ValidationError{Message: err.Error()}
	}

	if err := s.repo.UpdateProject(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// DeleteProject removes a project by its UUID.
func (s *ProjectService) DeleteProject(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteProject(ctx, id)
}
