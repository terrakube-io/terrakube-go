package terrakube

import (
	"context"
	"time"
)

// ModuleShareID identifies a grant linked from a module. Resolve it with
// ModuleShares.Get to read the consumer without following a cycle back to the module.
type ModuleShareID struct {
	ID string `jsonapi:"primary,module_share"`
}

// ModuleShare is an explicit grant to install stable versions of one module.
type ModuleShare struct {
	ID          string     `jsonapi:"primary,module_share"`
	ConsumerID  string     `jsonapi:"attr,consumerId"`
	CreatedBy   *string    `jsonapi:"attr,createdBy,omitempty"`
	CreatedDate *time.Time `jsonapi:"attr,createdDate,rfc3339,omitempty"`
	UpdatedBy   *string    `jsonapi:"attr,updatedBy,omitempty"`
	UpdatedDate *time.Time `jsonapi:"attr,updatedDate,rfc3339,omitempty"`
	Module      *Module    `jsonapi:"relation,module,omitempty"`
}

// ModuleShareService reads existing module grants. It does not change access.
type ModuleShareService struct {
	crudService[ModuleShare]
}

// List returns the grants visible to the caller for a module in its owning organization.
func (s *ModuleShareService) List(ctx context.Context, orgID, moduleID string, opts *ListOptions) ([]*ModuleShare, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "share")
	return s.list(ctx, path, opts)
}

// Get retrieves an existing module grant by ID, scoped to the owning organization and module.
func (s *ModuleShareService) Get(ctx context.Context, orgID, moduleID, shareID string) (*ModuleShare, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("moduleID", moduleID); err != nil {
		return nil, err
	}
	if err := validateID("shareID", shareID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "module", moduleID, "share", shareID)
	return s.get(ctx, path)
}
