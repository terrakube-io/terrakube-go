package terrakube

import "context"

// Organization represents a Terrakube organization resource.
type Organization struct {
	ManagedInCodeRepository    *string                      `jsonapi:"attr,managedInCodeRepository,omitempty"`
	ManagedInCodeMode          *string                      `jsonapi:"attr,managedInCodeMode,omitempty"`
	ProjectLandingTab          *string                      `jsonapi:"attr,projectLandingTab,omitempty"`
	DefaultProjectID           *string                      `jsonapi:"attr,default_project_id,omitempty"`
	DefaultAgent               *Agent                       `jsonapi:"relation,defaultAgent,omitempty"`
	PRApplyMinRequirement      *string                      `jsonapi:"attr,prApplyMinRequirement,omitempty"`
	ID                         string                       `jsonapi:"primary,organization"`
	Name                       string                       `jsonapi:"attr,name"`
	Description                *string                      `jsonapi:"attr,description"`
	ExecutionMode              string                       `jsonapi:"attr,executionMode"`
	Disabled                   bool                         `jsonapi:"attr,disabled"`
	Icon                       *string                      `jsonapi:"attr,icon"`
	Collections                []*Collection                `jsonapi:"relation,collection,omitempty"`
	Workspaces                 []*Workspace                 `jsonapi:"relation,workspace,omitempty"`
	Projects                   []*Project                   `jsonapi:"relation,project,omitempty"`
	Modules                    []*Module                    `jsonapi:"relation,module,omitempty"`
	Providers                  []*Provider                  `jsonapi:"relation,provider,omitempty"`
	Jobs                       []*Job                       `jsonapi:"relation,job,omitempty"`
	Teams                      []*Team                      `jsonapi:"relation,team,omitempty"`
	Vcs                        []*VCS                       `jsonapi:"relation,vcs,omitempty"`
	SSH                        []*SSH                       `jsonapi:"relation,ssh,omitempty"`
	Agents                     []*Agent                     `jsonapi:"relation,agent,omitempty"`
	Templates                  []*Template                  `jsonapi:"relation,template,omitempty"`
	OrganizationVariables      []*OrganizationVariable      `jsonapi:"relation,globalvar,omitempty"`
	Tags                       []*Tag                       `jsonapi:"relation,tag,omitempty"`
	NotificationConfigurations []*NotificationConfiguration `jsonapi:"relation,notificationConfiguration,omitempty"`
	PolicyExemption            []*PolicyExemption           `jsonapi:"relation,policyExemption,omitempty"`
	PolicySet                  []*PolicySet                 `jsonapi:"relation,policySet,omitempty"`
	Announcement               []*Announcement              `jsonapi:"relation,announcement,omitempty"`
	ProjectSummary             []*ProjectSummary            `jsonapi:"relation,projectSummary,omitempty"`
	ProviderPublishEvent       []*ProviderPublishEvent      `jsonapi:"relation,providerPublishEvent,omitempty"`
	ProviderSigningKey         []*ProviderSigningKey        `jsonapi:"relation,providerSigningKey,omitempty"`
}

// OrganizationService handles communication with the organization related
// methods of the Terrakube API.
type OrganizationService struct {
	crudService[Organization]
}

// List returns all organizations, optionally filtered.
// It returns a *APIError on server errors.
func (s *OrganizationService) List(ctx context.Context, opts *ListOptions) ([]*Organization, error) {
	path := s.client.apiPath("organization")
	return s.list(ctx, path, opts)
}

// Get retrieves an organization by ID.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *OrganizationService) Get(ctx context.Context, id string) (*Organization, error) {
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", id)
	return s.get(ctx, path)
}

// Create creates a new organization.
// It returns a *APIError on server errors.
func (s *OrganizationService) Create(ctx context.Context, org *Organization) (*Organization, error) {
	path := s.client.apiPath("organization")
	return s.create(ctx, path, org)
}

// CreateFields creates a new organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *APIError on server errors.
func (s *OrganizationService) CreateFields(ctx context.Context, p Patch) (*Organization, error) {
	path := s.client.apiPath("organization")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing organization. The organization's ID field must be set.
// It returns a *ValidationError if the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *OrganizationService) Update(ctx context.Context, org *Organization) (*Organization, error) {
	if err := validateID("organizationID", org.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", org.ID)
	// These relationships are server-maintained projections, even for administrators.
	writable := *org
	writable.ProjectSummary = nil
	writable.ProviderPublishEvent = nil
	updated, err := s.update(ctx, path, &writable)
	if updated == &writable {
		return org, err
	}
	return updated, err
}

// UpdateFields modifies only the attributes and relationships set in p on the organization
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if id is empty or p sets nothing, and a *APIError on server errors.
func (s *OrganizationService) UpdateFields(ctx context.Context, id string, p Patch) (*Organization, error) {
	if err := validateID("organizationID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes an organization by ID.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *OrganizationService) Delete(ctx context.Context, id string) error {
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", id)
	return s.del(ctx, path)
}
