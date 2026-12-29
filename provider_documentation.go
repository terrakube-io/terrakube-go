package terrakube

import (
	"context"
	"time"
)

// ProviderDocumentation represents a Terrakube provider documentation resource.
type ProviderDocumentation struct {
	Version     *ProviderVersion             `jsonapi:"relation,version,omitempty"`
	ID          string                       `jsonapi:"primary,provider_documentation"`
	Navigation  *string                      `jsonapi:"attr,navigation"`
	PageCount   *int32                       `jsonapi:"attr,pageCount"`
	TotalBytes  *int64                       `jsonapi:"attr,totalBytes"`
	CreatedBy   *string                      `jsonapi:"attr,createdBy"`
	CreatedDate *time.Time                   `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy   *string                      `jsonapi:"attr,updatedBy"`
	UpdatedDate *time.Time                   `jsonapi:"attr,updatedDate,rfc3339"`
	Page        []*ProviderDocumentationPage `jsonapi:"relation,page,omitempty"`
}

// ProviderDocumentationService handles communication with the provider documentation related
// methods of the Terrakube API.
type ProviderDocumentationService struct {
	crudService[ProviderDocumentation]
}

// Get retrieves a single provider documentation by ID.
// It returns a *ValidationError if orgID, providerID, versionID, or providerDocumentationID is empty and a *APIError on server errors.
func (s *ProviderDocumentationService) Get(ctx context.Context, orgID, providerID, versionID, providerDocumentationID string) (*ProviderDocumentation, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}
	if err := validateID("providerDocumentationID", providerDocumentationID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "documentation", providerDocumentationID)
	return s.get(ctx, path)
}

// Delete removes a provider documentation.
// It returns a *ValidationError if orgID, providerID, versionID, or providerDocumentationID is empty and a *APIError on server errors.
func (s *ProviderDocumentationService) Delete(ctx context.Context, orgID, providerID, versionID, providerDocumentationID string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("providerID", providerID); err != nil {
		return err
	}
	if err := validateID("versionID", versionID); err != nil {
		return err
	}
	if err := validateID("providerDocumentationID", providerDocumentationID); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "documentation", providerDocumentationID)
	return s.del(ctx, path)
}
