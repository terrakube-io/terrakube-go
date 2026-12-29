package terrakube

import (
	"context"
	"time"
)

// ProviderSigningKey represents an organization provider signing key.
type ProviderSigningKey struct {
	ID           string        `jsonapi:"primary,provider_signing_key"`
	ASCIIArmor   *string       `jsonapi:"attr,asciiArmor,omitempty"`
	KeyID        *string       `jsonapi:"attr,keyId,omitempty"`
	Fingerprint  *string       `jsonapi:"attr,fingerprint,omitempty"`
	Algorithm    *string       `jsonapi:"attr,algorithm,omitempty"`
	Identity     *string       `jsonapi:"attr,identity,omitempty"`
	ExpiresDate  *time.Time    `jsonapi:"attr,expiresDate,rfc3339,omitempty"`
	Description  *string       `jsonapi:"attr,description,omitempty"`
	CreatedBy    *string       `jsonapi:"attr,createdBy"`
	CreatedDate  *time.Time    `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy    *string       `jsonapi:"attr,updatedBy"`
	UpdatedDate  *time.Time    `jsonapi:"attr,updatedDate,rfc3339"`
	Organization *Organization `jsonapi:"relation,organization,omitempty"`
}

// ProviderSigningKeyService handles communication with the providerSigningKey-related endpoints of the Terrakube API.
type ProviderSigningKeyService struct {
	crudService[ProviderSigningKey]
}

// List returns all providerSigningKeys for an organization, optionally filtered.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProviderSigningKeyService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*ProviderSigningKey, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "providerSigningKey")
	return s.list(ctx, path, opts)
}

// Get retrieves a providerSigningKey by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ProviderSigningKeyService) Get(ctx context.Context, orgID, id string) (*ProviderSigningKey, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "providerSigningKey", id)
	return s.get(ctx, path)
}

// Create creates a new providerSigningKey within an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProviderSigningKeyService) Create(ctx context.Context, orgID string, providerSigningKey *ProviderSigningKey) (*ProviderSigningKey, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	// Elide derives identity, fingerprint and expiration from the public key.
	return s.CreateFields(ctx, orgID, Patch{Attributes: map[string]any{"asciiArmor": providerSigningKey.ASCIIArmor, "description": providerSigningKey.Description}})
}

// CreateFields creates a new providerSigningKey within an organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID is empty and a *APIError on server errors.
func (s *ProviderSigningKeyService) CreateFields(ctx context.Context, orgID string, p Patch) (*ProviderSigningKey, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "providerSigningKey")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing providerSigningKey within an organization. The providerSigningKey's ID field must be set.
// It returns a *ValidationError if orgID or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *ProviderSigningKeyService) Update(ctx context.Context, orgID string, providerSigningKey *ProviderSigningKey) (*ProviderSigningKey, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerSigningKeyID", providerSigningKey.ID); err != nil {
		return nil, err
	}

	return s.UpdateFields(ctx, orgID, providerSigningKey.ID, Patch{Attributes: map[string]any{"description": providerSigningKey.Description}})
}

// UpdateFields modifies only the attributes and relationships set in p on the providerSigningKey
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID or id is empty or p sets nothing, and a *APIError on server errors.
func (s *ProviderSigningKeyService) UpdateFields(ctx context.Context, orgID, id string, p Patch) (*ProviderSigningKey, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerSigningKeyID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "providerSigningKey", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a providerSigningKey by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *ProviderSigningKeyService) Delete(ctx context.Context, orgID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "providerSigningKey", id)
	return s.del(ctx, path)
}
