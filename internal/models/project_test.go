package models

import (
	"strings"
	"testing"
)

func TestProjectApplyDefaults(t *testing.T) {
	p := Project{
		Name: "  my-app  ",
	}
	p.ApplyDefaults()

	if p.Name != "my-app" {
		t.Fatalf("expected trimmed name 'my-app', got %q", p.Name)
	}
	if p.DefaultBranch != DefaultBranchName {
		t.Fatalf("expected default branch %q, got %q", DefaultBranchName, p.DefaultBranch)
	}
	if p.Status != ProjectStatusActive {
		t.Fatalf("expected default status %q, got %q", ProjectStatusActive, p.Status)
	}
}

func TestProjectValidate(t *testing.T) {
	tests := []struct {
		name    string
		project Project
		wantErr bool
	}{
		{
			name: "valid project",
			project: Project{
				Name:          "devdeploy-api",
				RepositoryURL: "https://github.com/example/devdeploy",
				DefaultBranch: "main",
				Status:        ProjectStatusActive,
			},
			wantErr: false,
		},
		{
			name: "empty name",
			project: Project{
				Name:   "   ",
				Status: ProjectStatusActive,
			},
			wantErr: true,
		},
		{
			name: "name too long",
			project: Project{
				Name:   strings.Repeat("a", MaxProjectNameLength+1),
				Status: ProjectStatusActive,
			},
			wantErr: true,
		},
		{
			name: "invalid repository url",
			project: Project{
				Name:          "valid-name",
				RepositoryURL: "not-a-valid-url",
				Status:        ProjectStatusActive,
			},
			wantErr: true,
		},
		{
			name: "unsupported url scheme",
			project: Project{
				Name:          "valid-name",
				RepositoryURL: "ftp://github.com/example/repo",
				Status:        ProjectStatusActive,
			},
			wantErr: true,
		},
		{
			name: "invalid status",
			project: Project{
				Name:   "valid-name",
				Status: "unknown",
			},
			wantErr: true,
		},
		{
			name: "valid archived status without repo url",
			project: Project{
				Name:   "valid-name",
				Status: ProjectStatusArchived,
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.project.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
