package models

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	MaxProjectNameLength = 100
	DefaultBranchName    = "main"

	ProjectStatusActive   = "active"
	ProjectStatusInactive = "inactive"
	ProjectStatusArchived = "archived"
)

var validProjectStatuses = map[string]bool{
	ProjectStatusActive:   true,
	ProjectStatusInactive: true,
	ProjectStatusArchived: true,
}

// Project represents a software project managed in DevDeploy.
type Project struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Name          string    `json:"name" gorm:"type:varchar(100);not null"`
	Description   string    `json:"description" gorm:"type:text"`
	RepositoryURL string    `json:"repository_url" gorm:"type:varchar(500)"`
	DefaultBranch string    `json:"default_branch" gorm:"type:varchar(100);not null;default:'main'"`
	Status        string    `json:"status" gorm:"type:varchar(50);not null;default:'active'"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// BeforeCreate ensures a UUID and default values are set before inserting into the database.
func (p *Project) BeforeCreate(_ *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	p.ApplyDefaults()
	return nil
}

// ApplyDefaults populates default branch and status when omitted.
func (p *Project) ApplyDefaults() {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.RepositoryURL = strings.TrimSpace(p.RepositoryURL)
	p.DefaultBranch = strings.TrimSpace(p.DefaultBranch)
	p.Status = strings.TrimSpace(p.Status)

	if p.DefaultBranch == "" {
		p.DefaultBranch = DefaultBranchName
	}
	if p.Status == "" {
		p.Status = ProjectStatusActive
	}
}

// Validate checks business and field-level rules for a Project.
func (p *Project) Validate() error {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return errors.New("project name is required")
	}
	if utf8.RuneCountInString(name) > MaxProjectNameLength {
		return errors.New("project name must be 100 characters or fewer")
	}

	if repoURL := strings.TrimSpace(p.RepositoryURL); repoURL != "" {
		parsed, err := url.ParseRequestURI(repoURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return errors.New("repository_url must be a valid http or https URL")
		}
	}

	status := strings.TrimSpace(p.Status)
	if status != "" && !validProjectStatuses[status] {
		return errors.New("status must be one of: active, inactive, archived")
	}

	return nil
}
