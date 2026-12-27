package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AyushRaj-10/devdeploy/Server/internal/handlers"
	"github.com/AyushRaj-10/devdeploy/Server/internal/models"
	"github.com/AyushRaj-10/devdeploy/Server/internal/repositories"
	"github.com/AyushRaj-10/devdeploy/Server/internal/routes"
	"github.com/AyushRaj-10/devdeploy/Server/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubProjectRepo struct {
	projects map[uuid.UUID]models.Project
}

func newStubProjectRepo() *stubProjectRepo {
	return &stubProjectRepo{projects: make(map[uuid.UUID]models.Project)}
}

func (r *stubProjectRepo) CreateProject(_ context.Context, project *models.Project) error {
	r.projects[project.ID] = *project
	return nil
}

func (r *stubProjectRepo) GetAllProjects(_ context.Context, page, limit int) ([]models.Project, int64, error) {
	all := make([]models.Project, 0, len(r.projects))
	for _, p := range r.projects {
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

func (r *stubProjectRepo) GetProjectByID(_ context.Context, id uuid.UUID) (*models.Project, error) {
	p, ok := r.projects[id]
	if !ok {
		return nil, repositories.ErrProjectNotFound
	}
	copyP := p
	return &copyP, nil
}

func (r *stubProjectRepo) UpdateProject(_ context.Context, project *models.Project) error {
	if _, ok := r.projects[project.ID]; !ok {
		return repositories.ErrProjectNotFound
	}
	r.projects[project.ID] = *project
	return nil
}

func (r *stubProjectRepo) DeleteProject(_ context.Context, id uuid.UUID) error {
	if _, ok := r.projects[id]; !ok {
		return repositories.ErrProjectNotFound
	}
	delete(r.projects, id)
	return nil
}

func setupTestRouter() (*gin.Engine, *stubProjectRepo) {
	gin.SetMode(gin.TestMode)
	repo := newStubProjectRepo()
	svc := services.NewProjectService(repo)
	handler := handlers.NewProjectHandler(svc)
	return routes.SetupRouter(handler), repo
}

func TestHealthEndpoint(t *testing.T) {
	router, _ := setupTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestProjectEndpointsCRUD(t *testing.T) {
	router, _ := setupTestRouter()

	// 1. Create project
	body := `{"name":"DevDeploy","description":"Test project","repository_url":"https://github.com/example/devdeploy"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var createResp struct {
		Success bool           `json:"success"`
		Message string         `json:"message"`
		Data    models.Project `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("failed to parse create response: %v", err)
	}
	if !createResp.Success || createResp.Data.ID == uuid.Nil {
		t.Fatalf("unexpected create response: %+v", createResp)
	}

	projectID := createResp.Data.ID.String()

	// 2. List projects
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects?page=1&limit=10", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on list, got %d", rec.Code)
	}

	// 3. Get project by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID, nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on get, got %d", rec.Code)
	}

	// 4. Update project
	updateBody := `{"name":"DevDeploy v2","status":"inactive"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/projects/"+projectID, bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on update, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Delete project
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+projectID, nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on delete, got %d", rec.Code)
	}

	// 6. Get deleted project -> 404
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID, nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 on deleted project, got %d", rec.Code)
	}
}

func TestProjectEndpointsErrorCases(t *testing.T) {
	router, _ := setupTestRouter()

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			name:       "malformed json on create",
			method:     http.MethodPost,
			path:       "/api/v1/projects",
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty name on create",
			method:     http.MethodPost,
			path:       "/api/v1/projects",
			body:       `{"name":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid uuid on get",
			method:     http.MethodGet,
			path:       "/api/v1/projects/not-a-uuid",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found on get",
			method:     http.MethodGet,
			path:       "/api/v1/projects/" + uuid.NewString(),
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid page query",
			method:     http.MethodGet,
			path:       "/api/v1/projects?page=abc",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
