package terrakube

import (
	"context"
	"time"
)

// Announcement represents an organization announcement.
type Announcement struct {
	ID             string        `jsonapi:"primary,announcement"`
	Title          *string       `jsonapi:"attr,title,omitempty"`
	Message        *string       `jsonapi:"attr,message,omitempty"`
	Severity       *string       `jsonapi:"attr,severity,omitempty"`
	Scope          *string       `jsonapi:"attr,scope,omitempty"`
	ScheduleType   *string       `jsonapi:"attr,scheduleType,omitempty"`
	StartsAt       *time.Time    `jsonapi:"attr,startsAt,rfc3339,omitempty"`
	EndsAt         *time.Time    `jsonapi:"attr,endsAt,rfc3339,omitempty"`
	Active         *bool         `jsonapi:"attr,active,omitempty"`
	Dismissible    *bool         `jsonapi:"attr,dismissible,omitempty"`
	DisplayOnLogin *bool         `jsonapi:"attr,displayOnLogin,omitempty"`
	CreatedBy      *string       `jsonapi:"attr,createdBy"`
	CreatedDate    *time.Time    `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy      *string       `jsonapi:"attr,updatedBy"`
	UpdatedDate    *time.Time    `jsonapi:"attr,updatedDate,rfc3339"`
	Organization   *Organization `jsonapi:"relation,organization,omitempty"`
}

// AnnouncementService handles communication with the announcement-related endpoints of the Terrakube API.
type AnnouncementService struct {
	crudService[Announcement]
}

// List returns all announcements for an organization, optionally filtered.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *AnnouncementService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*Announcement, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "announcement")
	return s.list(ctx, path, opts)
}

// Get retrieves an announcement by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *AnnouncementService) Get(ctx context.Context, orgID, id string) (*Announcement, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "announcement", id)
	return s.get(ctx, path)
}

// Create creates a new announcement within an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *AnnouncementService) Create(ctx context.Context, orgID string, announcement *Announcement) (*Announcement, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "announcement")
	return s.create(ctx, path, announcement)
}

// CreateFields creates a new announcement within an organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID is empty and a *APIError on server errors.
func (s *AnnouncementService) CreateFields(ctx context.Context, orgID string, p Patch) (*Announcement, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "announcement")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing announcement within an organization. The announcement's ID field must be set.
// It returns a *ValidationError if orgID or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *AnnouncementService) Update(ctx context.Context, orgID string, announcement *Announcement) (*Announcement, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("announcementID", announcement.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "announcement", announcement.ID)
	return s.update(ctx, path, announcement)
}

// UpdateFields modifies only the attributes and relationships set in p on the announcement
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID or id is empty or p sets nothing, and a *APIError on server errors.
func (s *AnnouncementService) UpdateFields(ctx context.Context, orgID, id string, p Patch) (*Announcement, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("announcementID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "announcement", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes an announcement by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *AnnouncementService) Delete(ctx context.Context, orgID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "announcement", id)
	return s.del(ctx, path)
}
