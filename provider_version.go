package terrakube

import (
	"context"
	"time"
)

// ProviderVersion represents a Terrakube provider version resource.
type ProviderVersion struct {
	Verified           *bool                  `jsonapi:"attr,verified,omitempty"`
	SigningKey         *ProviderSigningKey    `jsonapi:"relation,signingKey,omitempty"`
	Documentation      *ProviderDocumentation `jsonapi:"relation,documentation,omitempty"`
	ID                 string                 `jsonapi:"primary,version"`
	VersionNumber      string                 `jsonapi:"attr,versionNumber"`
	Protocols          *string                `jsonapi:"attr,protocols"`
	DeprecationMessage *string                `jsonapi:"attr,deprecationMessage"`
	Status             *string                `jsonapi:"attr,status"`
	CreatedBy          *string                `jsonapi:"attr,createdBy"`
	CreatedDate        *time.Time             `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy          *string                `jsonapi:"attr,updatedBy"`
	UpdatedDate        *time.Time             `jsonapi:"attr,updatedDate,rfc3339"`
	Provider           *Provider              `jsonapi:"relation,provider,omitempty"`
	Implementations    []*Implementation      `jsonapi:"relation,implementation,omitempty"`
}

// ProviderVersionService handles communication with the provider version
// related methods of the Terrakube API.
type ProviderVersionService struct {
	crudService[ProviderVersion]
}

// List returns all versions for the given provider within an organization.
// It returns a *ValidationError if orgID or providerID is empty and a *APIError on server errors.
func (s *ProviderVersionService) List(ctx context.Context, orgID, providerID string, opts *ListOptions) ([]*ProviderVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version")
	return s.list(ctx, path, opts)
}

// Get returns a single provider version by ID.
// It returns a *ValidationError if orgID, providerID, or id is empty and a *APIError on server errors.
func (s *ProviderVersionService) Get(ctx context.Context, orgID, providerID, id string) (*ProviderVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", id)
	return s.get(ctx, path)
}

// Create creates a new version for the given provider.
// It returns a *ValidationError if orgID or providerID is empty and a *APIError on server errors.
func (s *ProviderVersionService) Create(ctx context.Context, orgID, providerID string, version *ProviderVersion) (*ProviderVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version")
	return s.create(ctx, path, version.writable())
}

// CreateFields creates a new version for the given provider, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID or providerID is empty and a *APIError on server errors.
func (s *ProviderVersionService) CreateFields(ctx context.Context, orgID, providerID string, p Patch) (*ProviderVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing provider version. The version's ID field must be set.
// It returns a *ValidationError if orgID, providerID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ProviderVersionService) Update(ctx context.Context, orgID, providerID string, version *ProviderVersion) (*ProviderVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", version.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", version.ID)
	return s.update(ctx, path, version.writable())
}

// UpdateFields modifies only the attributes and relationships set in p on the provider version
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, providerID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ProviderVersionService) UpdateFields(ctx context.Context, orgID, providerID, id string, p Patch) (*ProviderVersion, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a provider version by ID.
// It returns a *ValidationError if orgID, providerID, or id is empty and a *APIError on server errors.
func (s *ProviderVersionService) Delete(ctx context.Context, orgID, providerID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("providerID", providerID); err != nil {
		return err
	}
	if err := validateID("versionID", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", id)
	return s.del(ctx, path)
}

// writable returns a copy without server-managed fields that Elide rejects on writes.
func (m ProviderVersion) writable() *ProviderVersion {
	m.Verified = nil
	m.SigningKey = nil
	m.Documentation = nil
	return &m
}
