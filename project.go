package terrakube

import (
	"context"
	"time"
)

// Project represents a Terrakube project resource.
type Project struct {
	OwnerTeam               *string          `jsonapi:"attr,ownerTeam,omitempty"`
	LandingTab              *string          `jsonapi:"attr,landingTab,omitempty"`
	DefaultTerraformVersion *string          `jsonapi:"attr,defaultTerraformVersion,omitempty"`
	DefaultTemplate         *string          `jsonapi:"attr,defaultTemplate,omitempty"`
	DefaultExecutionMode    *string          `jsonapi:"attr,defaultExecutionMode,omitempty"`
	InheritAgent            *bool            `jsonapi:"attr,inheritAgent,omitempty"`
	DefaultAgent            *Agent           `jsonapi:"relation,defaultAgent,omitempty"`
	ID                      string           `jsonapi:"primary,project"`
	Name                    string           `jsonapi:"attr,name"`
	Description             *string          `jsonapi:"attr,description"`
	CreatedBy               *string          `jsonapi:"attr,createdBy"`
	CreatedDate             *time.Time       `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy               *string          `jsonapi:"attr,updatedBy"`
	UpdatedDate             *time.Time       `jsonapi:"attr,updatedDate,rfc3339"`
	Organization            *Organization    `jsonapi:"relation,organization,omitempty"`
	ProjectAccess           []*ProjectAccess `jsonapi:"relation,projectAccess,omitempty"`
	ProjectTag              []*ProjectTag    `jsonapi:"relation,projectTag,omitempty"`
}

// ProjectService handles communication with the project-related endpoints of the Terrakube API.
type ProjectService struct {
	crudService[Project]
}

// List returns all projects for an organization, optionally filtered.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProjectService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*Project, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project")
	return s.list(ctx, path, opts)
}

// Get retrieves a project by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ProjectService) Get(ctx context.Context, orgID, id string) (*Project, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", id)
	return s.get(ctx, path)
}

// Create creates a new project within an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProjectService) Create(ctx context.Context, orgID string, project *Project) (*Project, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project")
	return s.create(ctx, path, project)
}

// CreateFields creates a new project within an organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID is empty and a *APIError on server errors.
func (s *ProjectService) CreateFields(ctx context.Context, orgID string, p Patch) (*Project, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing project within an organization. The project's ID field must be set.
// It returns a *ValidationError if orgID or the ID is empty and a *APIError on server errors.
// Start from the result of Get because zero values can overwrite stored attributes.
// Nil project defaults are omitted. Use UpdateFields to clear a default explicitly.
func (s *ProjectService) Update(ctx context.Context, orgID string, project *Project) (*Project, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", project.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", project.ID)
	return s.update(ctx, path, project)
}

// UpdateFields modifies only the attributes and relationships set in p on the project
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ProjectService) UpdateFields(ctx context.Context, orgID, id string, p Patch) (*Project, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a project by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ProjectService) Delete(ctx context.Context, orgID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "project", id)
	return s.del(ctx, path)
}

// ListTopLevel lists project resources accessible to the caller across all parents.
func (s *ProjectService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*Project, error) {
	path := s.client.apiPath("project")
	return s.list(ctx, path, opts)
}
