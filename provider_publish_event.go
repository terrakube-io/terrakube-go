package terrakube

import (
	"context"
	"time"
)

// ProviderPublishEvent represents a Terrakube provider publish event resource.
type ProviderPublishEvent struct {
	Organization  *Organization `jsonapi:"relation,organization,omitempty"`
	ID            string        `jsonapi:"primary,provider_publish_event"`
	Action        *string       `jsonapi:"attr,action"`
	Actor         *string       `jsonapi:"attr,actor"`
	Detail        *string       `jsonapi:"attr,detail"`
	ProviderName  *string       `jsonapi:"attr,providerName"`
	VersionNumber *string       `jsonapi:"attr,versionNumber"`
	CreatedDate   *time.Time    `jsonapi:"attr,createdDate,rfc3339"`
}

// ProviderPublishEventService handles communication with the provider publish event related
// methods of the Terrakube API.
type ProviderPublishEventService struct {
	crudService[ProviderPublishEvent]
}

// List returns all provider publish events for an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProviderPublishEventService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*ProviderPublishEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "providerPublishEvent")
	return s.list(ctx, path, opts)
}

// Get retrieves a single provider publish event by ID.
// It returns a *ValidationError if orgID or providerPublishEventID is empty and a *APIError on server errors.
func (s *ProviderPublishEventService) Get(ctx context.Context, orgID, providerPublishEventID string) (*ProviderPublishEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("providerPublishEventID", providerPublishEventID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "providerPublishEvent", providerPublishEventID)
	return s.get(ctx, path)
}
