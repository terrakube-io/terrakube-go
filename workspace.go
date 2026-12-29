package terrakube

import (
	"context"
	"time"
)

// Workspace represents a Terrakube workspace resource.
//
// RequireApproveToApply and RestrictApplyToConfiguredBranch are nil when the server does not
// return them (older Terrakube versions); a nil value is left out of requests, never sent as null.
type Workspace struct {
	InheritExecutionMode            *bool                        `jsonapi:"attr,inheritExecutionMode,omitempty"`
	InheritAgent                    *bool                        `jsonapi:"attr,inheritAgent,omitempty"`
	ProjectRemoteState              *bool                        `jsonapi:"attr,projectRemoteState,omitempty"`
	EffectiveExecutionMode          *string                      `jsonapi:"attr,effectiveExecutionMode,omitempty"`
	EffectiveAgentID                *string                      `jsonapi:"attr,effectiveAgentId,omitempty"`
	DriftStatus                     *string                      `jsonapi:"attr,driftStatus,omitempty"`
	DriftFirstSeen                  *time.Time                   `jsonapi:"attr,driftFirstSeen,rfc3339,omitempty"`
	DriftLastChecked                *time.Time                   `jsonapi:"attr,driftLastChecked,rfc3339,omitempty"`
	DriftJobID                      *int                         `jsonapi:"attr,driftJobId,omitempty"`
	DriftDetectionEnabled           *bool                        `jsonapi:"attr,driftDetectionEnabled,omitempty"`
	DriftScheduleMode               *string                      `jsonapi:"attr,driftScheduleMode,omitempty"`
	DriftCron                       *string                      `jsonapi:"attr,driftCron,omitempty"`
	DriftTimezone                   *string                      `jsonapi:"attr,driftTimezone,omitempty"`
	DriftAutoRemediate              *bool                        `jsonapi:"attr,driftAutoRemediate,omitempty"`
	DriftConsecutiveFailures        *int                         `jsonapi:"attr,driftConsecutiveFailures,omitempty"`
	DriftAutoPaused                 *bool                        `jsonapi:"attr,driftAutoPaused,omitempty"`
	DriftAdd                        *int                         `jsonapi:"attr,driftAdd,omitempty"`
	DriftChange                     *int                         `jsonapi:"attr,driftChange,omitempty"`
	DriftDestroy                    *int                         `jsonapi:"attr,driftDestroy,omitempty"`
	PolicyHardViolations            *int                         `jsonapi:"attr,policyHardViolations,omitempty"`
	PolicySoftViolations            *int                         `jsonapi:"attr,policySoftViolations,omitempty"`
	CurrentMonthlyCost              *float64                     `jsonapi:"attr,currentMonthlyCost,omitempty"`
	CostCurrency                    *string                      `jsonapi:"attr,costCurrency,omitempty"`
	CostUpdatedAt                   *time.Time                   `jsonapi:"attr,costUpdatedAt,rfc3339,omitempty"`
	ID                              string                       `jsonapi:"primary,workspace"`
	Name                            string                       `jsonapi:"attr,name"`
	Description                     *string                      `jsonapi:"attr,description"`
	Source                          string                       `jsonapi:"attr,source"`
	Branch                          string                       `jsonapi:"attr,branch"`
	Folder                          string                       `jsonapi:"attr,folder"`
	TemplateID                      string                       `jsonapi:"attr,defaultTemplate"`
	IaCType                         string                       `jsonapi:"attr,iacType"`
	IaCVersion                      string                       `jsonapi:"attr,terraformVersion"`
	ExecutionMode                   string                       `jsonapi:"attr,executionMode"`
	Deleted                         bool                         `jsonapi:"attr,deleted"`
	Locked                          bool                         `jsonapi:"attr,locked"`
	AllowRemoteApply                bool                         `jsonapi:"attr,allowRemoteApply"`
	GlobalRemoteState               bool                         `jsonapi:"attr,globalRemoteState"`
	SharedIDs                       *string                      `jsonapi:"attr,sharedIds"`
	LockDescription                 *string                      `jsonapi:"attr,lockDescription"`
	ModuleSSHKey                    *string                      `jsonapi:"attr,moduleSshKey"`
	LastJobStatus                   *string                      `jsonapi:"attr,lastJobStatus"`
	LastJobDate                     *time.Time                   `jsonapi:"attr,lastJobDate,rfc3339"`
	CreatedBy                       *string                      `jsonapi:"attr,createdBy"`
	CreatedDate                     *time.Time                   `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy                       *string                      `jsonapi:"attr,updatedBy"`
	UpdatedDate                     *time.Time                   `jsonapi:"attr,updatedDate,rfc3339"`
	PolicyComplianceStatus          *string                      `jsonapi:"attr,policyComplianceStatus"`
	RequireApproveToApply           *bool                        `jsonapi:"attr,requireApproveToApply,omitempty"`
	RestrictApplyToConfiguredBranch *bool                        `jsonapi:"attr,restrictApplyToConfiguredBranch,omitempty"`
	Organization                    *Organization                `jsonapi:"relation,organization,omitempty"`
	Vcs                             *VCS                         `jsonapi:"relation,vcs,omitempty"`
	Project                         *Project                     `jsonapi:"relation,project,omitempty"`
	SSH                             *SSH                         `jsonapi:"relation,ssh,omitempty"`
	Agent                           *Agent                       `jsonapi:"relation,agent,omitempty"`
	Webhook                         *Webhook                     `jsonapi:"relation,webhook,omitempty"`
	Variables                       []*Variable                  `jsonapi:"relation,variable,omitempty"`
	History                         []*History                   `jsonapi:"relation,history,omitempty"`
	Schedules                       []*WorkspaceSchedule         `jsonapi:"relation,schedule,omitempty"`
	Jobs                            []*Job                       `jsonapi:"relation,job,omitempty"`
	WorkspaceTags                   []*WorkspaceTag              `jsonapi:"relation,workspaceTag,omitempty"`
	References                      []*CollectionReference       `jsonapi:"relation,reference,omitempty"`
	Access                          []*WorkspaceAccess           `jsonapi:"relation,access,omitempty"`
	NotificationConfigurations      []*NotificationConfiguration `jsonapi:"relation,notificationConfiguration,omitempty"`
	RunTriggers                     []*RunTrigger                `jsonapi:"relation,runTriggers,omitempty"`
	SourceRunTriggers               []*RunTrigger                `jsonapi:"relation,sourceRunTriggers,omitempty"`
}

// WorkspaceService handles communication with the workspace related
// methods of the Terrakube API.
type WorkspaceService struct {
	crudService[Workspace]
}

// List returns all workspaces for an organization, optionally filtered.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *WorkspaceService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*Workspace, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace")
	return s.list(ctx, path, opts)
}

// Get retrieves a workspace by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *WorkspaceService) Get(ctx context.Context, orgID, id string) (*Workspace, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("id", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", id)
	return s.get(ctx, path)
}

// Create creates a new workspace within an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *WorkspaceService) Create(ctx context.Context, orgID string, ws *Workspace) (*Workspace, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace")
	return s.create(ctx, path, ws.writable())
}

// CreateFields creates a new workspace within an organization, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID is empty and a *APIError on server errors.
func (s *WorkspaceService) CreateFields(ctx context.Context, orgID string, p Patch) (*Workspace, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing workspace within an organization. The workspace's ID field must be set.
// It returns a *ValidationError if orgID or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *WorkspaceService) Update(ctx context.Context, orgID string, ws *Workspace) (*Workspace, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", ws.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", ws.ID)
	return s.update(ctx, path, ws.writable())
}

// UpdateFields modifies only the attributes and relationships set in p on the workspace
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID or id is empty or p sets nothing, and a *APIError on server errors.
func (s *WorkspaceService) UpdateFields(ctx context.Context, orgID, id string, p Patch) (*Workspace, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a workspace by ID within an organization.
// It returns a *ValidationError if orgID or id is empty and a *APIError on server errors.
func (s *WorkspaceService) Delete(ctx context.Context, orgID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("id", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "workspace", id)
	return s.del(ctx, path)
}

// GetByID retrieves a workspace by its ID alone, from the top-level /workspace/{id} path,
// for callers that do not know its parent resources.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *WorkspaceService) GetByID(ctx context.Context, id string) (*Workspace, error) {
	if err := validateID("workspaceID", id); err != nil {
		return nil, err
	}

	return s.get(ctx, s.client.apiPath("workspace", id))
}

// ListTopLevel lists workspace resources accessible to the caller across all parents.
func (s *WorkspaceService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*Workspace, error) {
	path := s.client.apiPath("workspace")
	return s.list(ctx, path, opts)
}

// writable returns a copy without server-managed fields that Elide rejects on writes.
func (m Workspace) writable() *Workspace {
	m.EffectiveAgentID = nil
	m.EffectiveExecutionMode = nil
	m.DriftStatus = nil
	m.DriftFirstSeen = nil
	m.DriftLastChecked = nil
	m.DriftJobID = nil
	m.DriftConsecutiveFailures = nil
	m.DriftAutoPaused = nil
	m.DriftAdd = nil
	m.DriftChange = nil
	m.DriftDestroy = nil
	m.PolicyHardViolations = nil
	m.PolicySoftViolations = nil
	m.CurrentMonthlyCost = nil
	m.CostCurrency = nil
	m.CostUpdatedAt = nil
	return &m
}
