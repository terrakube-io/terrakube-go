package terrakube

import (
	"context"
	"time"
)

// Implementation represents a Terrakube provider version implementation resource.
type Implementation struct {
	SizeBytes           *int64           `jsonapi:"attr,sizeBytes,omitempty"`
	ID                  string           `jsonapi:"primary,implementation"`
	Os                  string           `jsonapi:"attr,os"`
	Arch                string           `jsonapi:"attr,arch"`
	Filename            string           `jsonapi:"attr,filename"`
	DownloadURL         *string          `jsonapi:"attr,downloadUrl"`
	ShasumsURL          *string          `jsonapi:"attr,shasumsUrl"`
	ShasumsSignatureURL *string          `jsonapi:"attr,shasumsSignatureUrl"`
	Shasum              *string          `jsonapi:"attr,shasum"`
	KeyID               *string          `jsonapi:"attr,keyId"`
	ASCIIArmor          *string          `jsonapi:"attr,asciiArmor"`
	TrustSignature      *string          `jsonapi:"attr,trustSignature"`
	Source              *string          `jsonapi:"attr,source"`
	SourceURL           *string          `jsonapi:"attr,sourceUrl"`
	CreatedBy           *string          `jsonapi:"attr,createdBy"`
	CreatedDate         *time.Time       `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy           *string          `jsonapi:"attr,updatedBy"`
	UpdatedDate         *time.Time       `jsonapi:"attr,updatedDate,rfc3339"`
	Version             *ProviderVersion `jsonapi:"relation,version,omitempty"`
}

// ImplementationService handles communication with the implementation-related endpoints.
type ImplementationService struct {
	crudService[Implementation]
}

// List returns all implementations for a provider version.
// It returns a *ValidationError if orgID, providerID, or versionID is empty and a *APIError on server errors.
func (s *ImplementationService) List(ctx context.Context, orgID, providerID, versionID string, opts *ListOptions) ([]*Implementation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation")
	return s.list(ctx, path, opts)
}

// Get returns a single implementation by ID.
// It returns a *ValidationError if orgID, providerID, versionID, or id is empty and a *APIError on server errors.
func (s *ImplementationService) Get(ctx context.Context, orgID, providerID, versionID, id string) (*Implementation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}
	if err := validateID("implementationID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation", id)
	return s.get(ctx, path)
}

// Create creates a new implementation for a provider version.
// It returns a *ValidationError if orgID, providerID, or versionID is empty and a *APIError on server errors.
func (s *ImplementationService) Create(ctx context.Context, orgID, providerID, versionID string, impl *Implementation) (*Implementation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation")
	return s.create(ctx, path, impl.writable())
}

// CreateFields creates a new implementation for a provider version, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID, providerID, or versionID is empty and a *APIError on server errors.
func (s *ImplementationService) CreateFields(ctx context.Context, orgID, providerID, versionID string, p Patch) (*Implementation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing implementation. The implementation's ID field must be set.
// It returns a *ValidationError if orgID, providerID, versionID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ImplementationService) Update(ctx context.Context, orgID, providerID, versionID string, impl *Implementation) (*Implementation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}
	if err := validateID("implementationID", impl.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation", impl.ID)
	return s.update(ctx, path, impl.writable())
}

// UpdateFields modifies only the attributes and relationships set in p on the implementation
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, providerID, versionID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ImplementationService) UpdateFields(ctx context.Context, orgID, providerID, versionID, id string, p Patch) (*Implementation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}
	if err := validateID("implementationID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes an implementation by ID.
// It returns a *ValidationError if orgID, providerID, versionID, or id is empty and a *APIError on server errors.
func (s *ImplementationService) Delete(ctx context.Context, orgID, providerID, versionID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("providerID", providerID); err != nil {
		return err
	}
	if err := validateID("versionID", versionID); err != nil {
		return err
	}
	if err := validateID("implementationID", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "implementation", id)
	return s.del(ctx, path)
}

// ListTopLevel lists implementation resources accessible to the caller across all parents.
func (s *ImplementationService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*Implementation, error) {
	path := s.client.apiPath("implementation")
	return s.list(ctx, path, opts)
}

// writable returns a copy without server-managed fields that Elide rejects on writes.
func (m Implementation) writable() *Implementation {
	m.SizeBytes = nil
	return &m
}
