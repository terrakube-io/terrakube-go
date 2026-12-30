package terrakube

import "context"

const (
	// CollectionReferenceScopeWorkspace applies the collection to one workspace.
	CollectionReferenceScopeWorkspace = "WORKSPACE"
	// CollectionReferenceScopeProject applies the collection to all workspaces in a project.
	CollectionReferenceScopeProject = "PROJECT"
	// CollectionReferenceScopeOrganization applies the collection to all workspaces in the organization.
	CollectionReferenceScopeOrganization = "ORGANIZATION"
)

// CollectionReference attaches a variable collection to a target.
// Set Workspace and leave Scope nil for compatibility with older servers.
// Terrakube 2.35 defaults an omitted scope to WORKSPACE. For PROJECT set
// Project only. For ORGANIZATION leave both Workspace and Project nil.
// Older servers omit Scope when reading a reference.
type CollectionReference struct {
	Scope       *string     `jsonapi:"attr,scope,omitempty"`
	Project     *Project    `jsonapi:"relation,project,omitempty"`
	ID          string      `jsonapi:"primary,reference"`
	Description *string     `jsonapi:"attr,description"`
	Workspace   *Workspace  `jsonapi:"relation,workspace,omitempty"`
	Collection  *Collection `jsonapi:"relation,collection,omitempty"`
}

// CollectionReferenceService handles communication with the collection reference
// related methods of the Terrakube API.
type CollectionReferenceService struct {
	crudService[CollectionReference]
}

// List returns all references for the given collection.
// It returns a *ValidationError if orgID or collectionID is empty and a *APIError on server errors.
func (s *CollectionReferenceService) List(ctx context.Context, orgID, collectionID string, opts *ListOptions) ([]*CollectionReference, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("collectionID", collectionID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "collection", collectionID, "reference")
	return s.list(ctx, path, opts)
}

// Get returns a single collection reference by ID using the flat endpoint.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *CollectionReferenceService) Get(ctx context.Context, id string) (*CollectionReference, error) {
	if err := validateID("referenceID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("reference", id)
	return s.get(ctx, path)
}

// Create creates a new reference in the given collection.
// It returns a *ValidationError if orgID or collectionID is empty and a *APIError on server errors.
func (s *CollectionReferenceService) Create(ctx context.Context, orgID, collectionID string, ref *CollectionReference) (*CollectionReference, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("collectionID", collectionID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "collection", collectionID, "reference")
	return s.create(ctx, path, ref)
}

// CreateFields creates a new reference in the given collection, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID or collectionID is empty and a *APIError on server errors.
func (s *CollectionReferenceService) CreateFields(ctx context.Context, orgID, collectionID string, p Patch) (*CollectionReference, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("collectionID", collectionID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "collection", collectionID, "reference")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing collection reference using the flat endpoint.
// The reference's ID field must be set.
// It returns a *ValidationError if the ID is empty and a *APIError on server errors.
// On Terrakube 2.35 the target is fixed at creation. Use UpdateFields for
// description changes to avoid resending the scope and target.
func (s *CollectionReferenceService) Update(ctx context.Context, ref *CollectionReference) (*CollectionReference, error) {
	if err := validateID("referenceID", ref.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("reference", ref.ID)
	return s.update(ctx, path, ref)
}

// UpdateFields modifies only the attributes and relationships set in p on the collection reference
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if id is empty or p sets nothing, and a *APIError on server errors.
func (s *CollectionReferenceService) UpdateFields(ctx context.Context, id string, p Patch) (*CollectionReference, error) {
	if err := validateID("referenceID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("reference", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a collection reference by ID using the flat endpoint.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *CollectionReferenceService) Delete(ctx context.Context, id string) error {
	if err := validateID("referenceID", id); err != nil {
		return err
	}

	path := s.client.apiPath("reference", id)
	return s.del(ctx, path)
}

// ListTopLevel lists reference resources accessible to the caller across all parents.
func (s *CollectionReferenceService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*CollectionReference, error) {
	path := s.client.apiPath("reference")
	return s.list(ctx, path, opts)
}
