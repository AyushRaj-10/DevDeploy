package services

import (
	"context"
	"errors"
	"testing"

	"github.com/AyushRaj-10/devdeploy/Server/internal/models"
	"github.com/AyushRaj-10/devdeploy/Server/internal/repositories"
	"github.com/google/uuid"
)

type mockProjectRepo struct {
	projects map[uuid.UUID]models.Project
}

func newMockProjectRepo() *mockProjectRepo {
	return &mockProjectRepo{
		projects: make(map[uuid.UUID]models.Project),
	}
}

func (m *mockProjectRepo) CreateProject(_ context.Context, project *models.Project) error {
	m.projects[project.ID] = *project
	return nil
}

func (m *mockProjectRepo) GetAllProjects(_ context.Context, page, limit int) ([]models.Project, int64, error) {
	all := make([]models.Project, 0, len(m.projects))
	for _, p := range m.projects {
		all = append(all, p)
	}
	total := int64(len(all))
	start := (page - 1) * limit
	if start >= len(all) {
		return []models.Project{}, total, nil
	}
	end := start + limit
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (m *mockProjectRepo) GetProjectByID(_ context.Context, id uuid.UUID) (*models.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return nil, repositories.ErrProjectNotFound
	}
	copyP := p
	return &copyP, nil
}

func (m *mockProjectRepo) UpdateProject(_ context.Context, project *models.Project) error {
	if _, ok := m.projects[project.ID]; !ok {
		return repositories.ErrProjectNotFound
	}
	m.projects[project.ID] = *project
	return nil
}

func (m *mockProjectRepo) DeleteProject(_ context.Context, id uuid.UUID) error {
	if _, ok := m.projects[id]; !ok {
		return repositories.ErrProjectNotFound
	}
	delete(m.projects, id)
	return nil
}

func TestProjectServiceCreateAndGet(t *testing.T) {
	repo := newMockProjectRepo()
	svc := NewProjectService(repo)
	ctx := context.Background()

	created, err := svc.CreateProject(ctx, CreateProjectInput{
		Name:          "DevDeploy",
		Description:   "Deployment platform",
		RepositoryURL: "https://github.com/example/devdeploy",
	})
	if err != nil {
		t.Fatalf("unexpected error creating project: %v", err)
	}
	if created.DefaultBranch != models.DefaultBranchName {
		t.Fatalf("expected default branch %q, got %q", models.DefaultBranchName, created.DefaultBranch)
	}
	if created.Status != models.ProjectStatusActive {
		t.Fatalf("expected default status %q, got %q", models.ProjectStatusActive, created.Status)
	}

	fetched, err := svc.GetProjectByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error fetching project: %v", err)
	}
	if fetched.Name != "DevDeploy" {
		t.Fatalf("expected name 'DevDeploy', got %q", fetched.Name)
	}
}

func TestProjectServiceCreateValidationError(t *testing.T) {
	svc := NewProjectService(newMockProjectRepo())
	_, err := svc.CreateProject(context.Background(), CreateProjectInput{Name: ""})
	if !IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

func TestProjectServicePagination(t *testing.T) {
	repo := newMockProjectRepo()
	svc := NewProjectService(repo)
	ctx := context.Background()

	for i := 0; i < 15; i++ {
		_, err := svc.CreateProject(ctx, CreateProjectInput{Name: "Project"})
		if err != nil {
			t.Fatalf("failed to seed project: %v", err)
		}
	}

	res, err := svc.GetAllProjects(ctx, 0, 500)
	if err != nil {
		t.Fatalf("unexpected error listing projects: %v", err)
	}
	if res.Pagination.Page != DefaultPage {
		t.Fatalf("expected page %d, got %d", DefaultPage, res.Pagination.Page)
	}
	if res.Pagination.Limit != MaxLimit {
		t.Fatalf("expected capped limit %d, got %d", MaxLimit, res.Pagination.Limit)
	}
	if res.Pagination.Total != 15 || res.Pagination.TotalPages != 1 {
		t.Fatalf("unexpected pagination totals: %+v", res.Pagination)
	}
}

func TestProjectServiceUpdateAndDelete(t *testing.T) {
	repo := newMockProjectRepo()
	svc := NewProjectService(repo)
	ctx := context.Background()

	created, err := svc.CreateProject(ctx, CreateProjectInput{Name: "Initial"})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	newName := "Updated"
	newStatus := models.ProjectStatusInactive
	updated, err := svc.UpdateProject(ctx, created.ID, UpdateProjectInput{
		Name:   &newName,
		Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}
	if updated.Name != "Updated" || updated.Status != models.ProjectStatusInactive {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}

	if err := svc.DeleteProject(ctx, created.ID); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}

	_, err = svc.GetProjectByID(ctx, created.ID)
	if !errors.Is(err, repositories.ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound after delete, got %v", err)
	}
}
