package terrakube

import "context"

// ProviderDocumentationPage represents a Terrakube provider documentation page resource.
type ProviderDocumentationPage struct {
	Documentation *ProviderDocumentation `jsonapi:"relation,documentation,omitempty"`
	ID            string                 `jsonapi:"primary,provider_documentation_page"`
	Content       *string                `jsonapi:"attr,content"`
	Description   *string                `jsonapi:"attr,description"`
	Kind          *string                `jsonapi:"attr,kind"`
	Slug          *string                `jsonapi:"attr,slug"`
	Subcategory   *string                `jsonapi:"attr,subcategory"`
	Title         *string                `jsonapi:"attr,title"`
}

// ProviderDocumentationPageService handles communication with the provider documentation page related
// methods of the Terrakube API.
type ProviderDocumentationPageService struct {
	crudService[ProviderDocumentationPage]
}

// List returns all provider documentation pages for a documentation.
// It returns a *ValidationError if orgID, providerID, versionID, or documentationID is empty and a *APIError on server errors.
func (s *ProviderDocumentationPageService) List(ctx context.Context, orgID, providerID, versionID, documentationID string, opts *ListOptions) ([]*ProviderDocumentationPage, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}
	if err := validateID("documentationID", documentationID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "documentation", documentationID, "page")
	return s.list(ctx, path, opts)
}

// Get retrieves a single provider documentation page by ID.
// It returns a *ValidationError if orgID, providerID, versionID, documentationID, or providerDocumentationPageID is empty and a *APIError on server errors.
func (s *ProviderDocumentationPageService) Get(ctx context.Context, orgID, providerID, versionID, documentationID, providerDocumentationPageID string) (*ProviderDocumentationPage, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerID", providerID); err != nil {
		return nil, err
	}
	if err := validateID("versionID", versionID); err != nil {
		return nil, err
	}
	if err := validateID("documentationID", documentationID); err != nil {
		return nil, err
	}
	if err := validateID("providerDocumentationPageID", providerDocumentationPageID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "provider", providerID, "version", versionID, "documentation", documentationID, "page", providerDocumentationPageID)
	return s.get(ctx, path)
}
