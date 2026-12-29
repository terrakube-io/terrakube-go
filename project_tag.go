package terrakube

import (
	"context"
	"time"
)

// ProjectTag represents a tag association on a project.
type ProjectTag struct {
	ID          string     `jsonapi:"primary,project_tag"`
	TagID       string     `jsonapi:"attr,tagId"`
	CreatedBy   *string    `jsonapi:"attr,createdBy"`
	CreatedDate *time.Time `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy   *string    `jsonapi:"attr,updatedBy"`
	UpdatedDate *time.Time `jsonapi:"attr,updatedDate,rfc3339"`
	Value       *string    `jsonapi:"attr,value"`
	Project     *Project   `jsonapi:"relation,project,omitempty"`
}

// ProjectTagService handles communication with the project tag related
// methods of the Terrakube API.
type ProjectTagService struct {
	crudService[ProjectTag]
}

// List returns all tags for a project.
// It returns a *ValidationError if orgID or projectID is empty and a *APIError on server errors.
func (s *ProjectTagService) List(ctx context.Context, orgID, projectID string, opts *ListOptions) ([]*ProjectTag, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag")
	return s.list(ctx, path, opts)
}

// Get retrieves a single project tag by ID.
// It returns a *ValidationError if orgID, projectID, or tagID is empty and a *APIError on server errors.
func (s *ProjectTagService) Get(ctx context.Context, orgID, projectID, tagID string) (*ProjectTag, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}
	if err := validateID("tagID", tagID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag", tagID)
	return s.get(ctx, path)
}

// Create creates a new tag association on a project.
// It returns a *ValidationError if orgID or projectID is empty and a *APIError on server errors.
func (s *ProjectTagService) Create(ctx context.Context, orgID, projectID string, tag *ProjectTag) (*ProjectTag, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag")
	return s.create(ctx, path, tag)
}

// CreateFields creates a new tag association on a project, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID or projectID is empty and a *APIError on server errors.
func (s *ProjectTagService) CreateFields(ctx context.Context, orgID, projectID string, p Patch) (*ProjectTag, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing project tag. The project tag's ID field must be set.
// It returns a *ValidationError if orgID, projectID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ProjectTagService) Update(ctx context.Context, orgID, projectID string, tag *ProjectTag) (*ProjectTag, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}
	if err := validateID("tagID", tag.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag", tag.ID)
	return s.update(ctx, path, tag)
}

// UpdateFields modifies only the attributes and relationships set in p on the project tag
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, projectID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ProjectTagService) UpdateFields(ctx context.Context, orgID, projectID, id string, p Patch) (*ProjectTag, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectID", projectID); err != nil {
		return nil, err
	}
	if err := validateID("tagID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a tag association from a project.
// It returns a *ValidationError if orgID, projectID, or tagID is empty and a *APIError on server errors.
func (s *ProjectTagService) Delete(ctx context.Context, orgID, projectID, tagID string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("projectID", projectID); err != nil {
		return err
	}
	if err := validateID("tagID", tagID); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "project", projectID, "projectTag", tagID)
	return s.del(ctx, path)
}
