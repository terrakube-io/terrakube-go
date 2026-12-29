package terrakube

import (
	"context"
	"time"
)

// ProjectSummary represents a Terrakube project summary resource.
type ProjectSummary struct {
	ID                   string           `jsonapi:"primary,project_summary"`
	AttentionCount       *int64           `jsonapi:"attr,attentionCount"`
	CliDrivenCount       *int64           `jsonapi:"attr,cliDrivenCount"`
	CompletedCount       *int64           `jsonapi:"attr,completedCount"`
	CompliantCount       *int64           `jsonapi:"attr,compliantCount"`
	Description          *string          `jsonapi:"attr,description"`
	DriftedCount         *int64           `jsonapi:"attr,driftedCount"`
	ExemptedCount        *int64           `jsonapi:"attr,exemptedCount"`
	FailedCount          *int64           `jsonapi:"attr,failedCount"`
	HardViolationCount   *int64           `jsonapi:"attr,hardViolationCount"`
	HasRun               *int64           `jsonapi:"attr,hasRun"`
	LastRunAt            *time.Time       `jsonapi:"attr,lastRunAt,rfc3339"`
	LockedCount          *int64           `jsonapi:"attr,lockedCount"`
	Name                 *string          `jsonapi:"attr,name"`
	NeverRunCount        *int64           `jsonapi:"attr,neverRunCount"`
	NoRunStatusCount     *int64           `jsonapi:"attr,noRunStatusCount"`
	NonCompliantCount    *int64           `jsonapi:"attr,nonCompliantCount"`
	OrganizationID       *string          `jsonapi:"attr,organizationId"`
	OwnerTeam            *string          `jsonapi:"attr,ownerTeam"`
	QueuedCount          *int64           `jsonapi:"attr,queuedCount"`
	QueuedJobCount       *int64           `jsonapi:"attr,queuedJobCount"`
	QueuedSince          map[string]any   `jsonapi:"attr,queuedSince"`
	RunningCount         *int64           `jsonapi:"attr,runningCount"`
	SoftViolationCount   *int64           `jsonapi:"attr,softViolationCount"`
	TeamCount            *int64           `jsonapi:"attr,teamCount"`
	VCSDrivenCount       *int64           `jsonapi:"attr,vcsDrivenCount"`
	WaitingApprovalCount *int64           `jsonapi:"attr,waitingApprovalCount"`
	WorkspaceCount       *int64           `jsonapi:"attr,workspaceCount"`
	Organization         *Organization    `jsonapi:"relation,organization,omitempty"`
	ProjectAccess        []*ProjectAccess `jsonapi:"relation,projectAccess,omitempty"`
}

// ProjectSummaryService handles communication with the project summary related
// methods of the Terrakube API.
type ProjectSummaryService struct {
	crudService[ProjectSummary]
}

// List returns all project summaries for an organization.
// It returns a *ValidationError if orgID is empty and a *APIError on server errors.
func (s *ProjectSummaryService) List(ctx context.Context, orgID string, opts *ListOptions) ([]*ProjectSummary, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "projectSummary")
	return s.list(ctx, path, opts)
}

// Get retrieves a single project summary by ID.
// It returns a *ValidationError if orgID or projectSummaryID is empty and a *APIError on server errors.
func (s *ProjectSummaryService) Get(ctx context.Context, orgID, projectSummaryID string) (*ProjectSummary, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("projectSummaryID", projectSummaryID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "projectSummary", projectSummaryID)
	return s.get(ctx, path)
}
