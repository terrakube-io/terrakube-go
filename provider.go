package terrakube

import (
	"context"
	"time"
)

// Provider represents a Terrakube provider resource within an organization.
type Provider struct {
	Hosted            *bool              `jsonapi:"attr,hosted,omitempty"`
	ID                string             `jsonapi:"primary,provider"`
	Name              string             `jsonapi:"attr,name"`
	Description       *string            `jsonapi:"attr,description"`
	Imported          bool               `jsonapi:"attr,imported"`
	RegistryNamespace *string            `jsonapi:"attr,registryNamespace,omitempty"`
	CreatedBy         *string            `jsonapi:"attr,createdBy"`
	CreatedDate       *time.Time         `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy         *string            `jsonapi:"attr,updatedBy"`
	UpdatedDate       *time.Time         `jsonapi:"attr,updatedDate,rfc3339"`
	Organization      *Organization      `jsonapi:"relation,organization,omitempty"`
	Versions          []*ProviderVersion `jsonapi:"relation,version,omitempty"`
}

// ProviderService handles communication with the provider related methods of
// the Terrakube API.
type ProviderService struct {
	crudService[Provider]
}

// List returns all providers for the given organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProviderService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*Provider, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider")
	return s.list(ctx, path, opts)
}

// Get returns a single provider by ID.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ProviderService) Get(ctx context.Context, orgID, id string) (*Provider, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", id)
	return s.get(ctx, path)
}

// Create creates a new provider in the given organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProviderService) Create(ctx context.Context, orgID string, provider *Provider) (*Provider, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider")
	return s.create(ctx, path, provider)
}

// CreateFields creates a new provider in the given organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID is empty and a *APIError on server errors.
func (s *ProviderService) CreateFields(ctx context.Context, orgID string, p Patch) (*Provider, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing provider. The provider's ID field must be set.
// It returns a *ValidationError if orgID or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ProviderService) Update(ctx context.Context, orgID string, provider *Provider) (*Provider, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", provider.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", provider.ID)
	if provider.Hosted != nil && *provider.Hosted {
		return s.UpdateFields(ctx, orgID, provider.ID, Patch{Attributes: map[string]any{"description": provider.Description}})
	}
	writable := *provider
	writable.Hosted = nil
	return s.update(ctx, path, &writable)
}

// UpdateFields modifies only the attributes and relationships set in p on the provider
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ProviderService) UpdateFields(ctx context.Context, orgID, id string, p Patch) (*Provider, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a provider by ID.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ProviderService) Delete(ctx context.Context, orgID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("providerID", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "provider", id)
	return s.del(ctx, path)
}
