package terrakube

import "context"

// ModuleVersion represents a Terrakube module version resource.
type ModuleVersion struct {
	ID                 string  `jsonapi:"primary,module_version"`
	Version            string  `jsonapi:"attr,version"`
	Commit             *string `jsonapi:"attr,commit"`
	GitTag             *string `jsonapi:"attr,gitTag,omitempty"`
	PreviewBranch      *string `jsonapi:"attr,previewBranch,omitempty"` // Read-only. Set for branch previews.
	PreviewSHA256      *string `jsonapi:"attr,previewSha256,omitempty"` // Read-only. Digest of the preview archive.
	DeprecationMessage *string `jsonapi:"attr,deprecationMessage"`
	Status             *string `jsonapi:"attr,status"`
	Module             *Module `jsonapi:"relation,module,omitempty"`
}

// ModuleVersionService handles communication with the module version endpoints.
type ModuleVersionService struct {
	crudService[ModuleVersion]
}

// List returns all versions for a module.
// It returns a *ValidationError if orgID or moduleID is empty and a *APIError on server errors.
func (s *ModuleVersionService) List(ctx context.Context, orgID, moduleID string, opts *ListOptions) ([]*ModuleVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version")
	return s.list(ctx, path, opts)
}

// Get returns a single module version by ID.
// It returns a *ValidationError if orgID, moduleID, or id is empty and a *APIError on server errors.
func (s *ModuleVersionService) Get(ctx context.Context, orgID, moduleID, id string) (*ModuleVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version", id)
	return s.get(ctx, path)
}

// Create creates a new version for a module.
// It returns a *ValidationError if orgID or moduleID is empty and a *APIError on server errors.
func (s *ModuleVersionService) Create(ctx context.Context, orgID, moduleID string, version *ModuleVersion) (*ModuleVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version")
	return s.create(ctx, path, version)
}

// CreateFields creates a new version for a module, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID or moduleID is empty and a *APIError on server errors.
func (s *ModuleVersionService) CreateFields(ctx context.Context, orgID, moduleID string, p Patch) (*ModuleVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing module version. The version's ID field must be set.
// It returns a *ValidationError if orgID, moduleID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ModuleVersionService) Update(ctx context.Context, orgID, moduleID string, version *ModuleVersion) (*ModuleVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", version.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version", version.ID)
	return s.update(ctx, path, version)
}

// UpdateFields modifies only the attributes and relationships set in p on the module version
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, moduleID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ModuleVersionService) UpdateFields(ctx context.Context, orgID, moduleID, id string, p Patch) (*ModuleVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a module version by ID.
// It returns a *ValidationError if orgID, moduleID, or id is empty and a *APIError on server errors.
func (s *ModuleVersionService) Delete(ctx context.Context, orgID, moduleID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return err
	}
	if err := validateID("versionID", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "version", id)
	return s.del(ctx, path)
}
