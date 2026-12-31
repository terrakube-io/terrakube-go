package terrakube

import (
	"context"
	"time"
)

// Module represents a Terrakube module resource.
type Module struct {
	RefreshRevision   *int64           `jsonapi:"attr,refreshRevision,omitempty"` // Read-only. Older servers omit it.
	NextRefresh       *time.Time       `jsonapi:"attr,nextRefresh,rfc3339,omitempty"`
	LastRefresh       *time.Time       `jsonapi:"attr,lastRefresh,rfc3339,omitempty"`
	LastTagDetectedAt *time.Time       `jsonapi:"attr,lastTagDetectedAt,rfc3339,omitempty"`
	LastRefreshError  *string          `jsonapi:"attr,lastRefreshError,omitempty"`
	ID                string           `jsonapi:"primary,module"`
	Name              string           `jsonapi:"attr,name"`
	Description       string           `jsonapi:"attr,description"`
	Provider          string           `jsonapi:"attr,provider"`
	Source            string           `jsonapi:"attr,source"`
	Folder            *string          `jsonapi:"attr,folder"`
	TagPrefix         *string          `jsonapi:"attr,tagPrefix"`
	DownloadQuantity  int              `jsonapi:"attr,downloadQuantity"`
	LatestVersion     *string          `jsonapi:"attr,latestVersion,omitempty"`
	RegistryPath      *string          `jsonapi:"attr,registryPath,omitempty"`
	CreatedBy         *string          `jsonapi:"attr,createdBy"`
	CreatedDate       *time.Time       `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy         *string          `jsonapi:"attr,updatedBy"`
	UpdatedDate       *time.Time       `jsonapi:"attr,updatedDate,rfc3339"`
	Organization      *Organization    `jsonapi:"relation,organization,omitempty"`
	Vcs               *VCS             `jsonapi:"relation,vcs,omitempty"`
	SSH               *SSH             `jsonapi:"relation,ssh,omitempty"`
	Shares            []*ModuleShareID `jsonapi:"relation,share,omitempty"`
	Versions          []*ModuleVersion `jsonapi:"relation,version,omitempty"`
}

// ModuleService handles communication with the module related
// methods of the Terrakube API.
type ModuleService struct {
	crudService[Module]
}

// List returns all modules for an organization, optionally filtered.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ModuleService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*Module, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module")
	return s.list(ctx, path, opts)
}

// Get retrieves a module by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ModuleService) Get(ctx context.Context, orgID, id string) (*Module, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", id)
	return s.get(ctx, path)
}

// Create creates a new module within an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ModuleService) Create(ctx context.Context, orgID string, mod *Module) (*Module, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module")
	return s.create(ctx, path, mod.writable())
}

// CreateFields creates a new module within an organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID is empty and a *APIError on server errors.
func (s *ModuleService) CreateFields(ctx context.Context, orgID string, p Patch) (*Module, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing module within an organization. The module's ID field must be set.
// It returns a *ValidationError if orgID or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ModuleService) Update(ctx context.Context, orgID string, mod *Module) (*Module, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", mod.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", mod.ID)
	return s.update(ctx, path, mod.writable())
}

// UpdateFields modifies only the attributes and relationships set in p on the module
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ModuleService) UpdateFields(ctx context.Context, orgID, id string, p Patch) (*Module, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a module by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ModuleService) Delete(ctx context.Context, orgID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "module", id)
	return s.del(ctx, path)
}

// writable returns a copy without server-managed fields that Elide rejects on writes.
func (m Module) writable() *Module {
	m.NextRefresh = nil
	m.LastRefresh = nil
	m.LastTagDetectedAt = nil
	m.LastRefreshError = nil
	return &m
}
