package terrakube

import (
	"context"
	"time"
)

// GithubAppToken represents a GitHub App token visible to the registry service.
type GithubAppToken struct {
	ID             string     `jsonapi:"primary,github_app_token"`
	VCSID          *string    `jsonapi:"attr,vcsId,omitempty"` // Read-only. Older servers omit it.
	AppID          string     `jsonapi:"attr,appId"`
	InstallationID string     `jsonapi:"attr,installationId"`
	Owner          string     `jsonapi:"attr,owner"`
	Token          *string    `jsonapi:"attr,token"`
	ExpiresAt      *time.Time `jsonapi:"attr,expiresAt,omitempty,rfc3339"`
	CreatedBy      *string    `jsonapi:"attr,createdBy"`
	CreatedDate    *time.Time `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy      *string    `jsonapi:"attr,updatedBy"`
	UpdatedDate    *time.Time `jsonapi:"attr,updatedDate,rfc3339"`
}

// GithubAppTokenService handles GitHub App tokens. Only the registry service
// may read this resource. The SDK retains its original write methods for
// source compatibility. Terrakube 2.35 rejects all writes.
type GithubAppTokenService struct {
	crudService[GithubAppToken]
}

// List returns GitHub App tokens for the registry service.
// It returns an *APIError on server errors.
func (s *GithubAppTokenService) List(ctx context.Context, opts *ListOptions) ([]*GithubAppToken, error) {
	path := s.client.apiPath("github_app_token")
	return s.list(ctx, path, opts)
}

// Get returns a GitHub App token by ID for the registry service.
// It returns a *ValidationError if id is empty and an *APIError on server errors.
func (s *GithubAppTokenService) Get(ctx context.Context, id string) (*GithubAppToken, error) {
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("github_app_token", id)
	return s.get(ctx, path)
}

// Create omits VCSID from the legacy request.
// Terrakube 2.35 rejects writes and the SDK returns an *APIError.
func (s *GithubAppTokenService) Create(ctx context.Context, token *GithubAppToken) (*GithubAppToken, error) {
	path := s.client.apiPath("github_app_token")
	return s.create(ctx, path, token)
}

// CreateFields sends only the fields in p for compatibility with legacy callers.
// Terrakube 2.35 rejects writes and the SDK returns an *APIError.
func (s *GithubAppTokenService) CreateFields(ctx context.Context, p Patch) (*GithubAppToken, error) {
	path := s.client.apiPath("github_app_token")
	return s.createFields(ctx, path, p)
}

// Update omits VCSID from the legacy request.
// It returns a *ValidationError if the ID is empty and an *APIError on server errors.
// Terrakube 2.35 rejects writes.
func (s *GithubAppTokenService) Update(ctx context.Context, token *GithubAppToken) (*GithubAppToken, error) {
	if err := validateID("githubAppTokenID", token.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("github_app_token", token.ID)
	return s.update(ctx, path, token)
}

// UpdateFields sends only the fields in p for compatibility with legacy callers.
// It returns a *ValidationError if id is empty or p sets nothing, and an *APIError on server errors.
// Terrakube 2.35 rejects writes.
func (s *GithubAppTokenService) UpdateFields(ctx context.Context, id string, p Patch) (*GithubAppToken, error) {
	if err := validateID("githubAppTokenID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("github_app_token", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete submits a legacy deletion request by ID.
// It returns a *ValidationError if id is empty and an *APIError on server errors.
// Terrakube 2.35 rejects writes.
func (s *GithubAppTokenService) Delete(ctx context.Context, id string) error {
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("github_app_token", id)
	return s.del(ctx, path)
}
