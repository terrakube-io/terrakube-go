package terrakube

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// PolicyOverride represents a Terrakube policy override resource.
type PolicyOverride struct {
	ID            string            `jsonapi:"primary,policy_override"`
	Justification *string           `jsonapi:"attr,justification"`
	OverriddenAt  *time.Time        `jsonapi:"attr,overriddenAt,rfc3339"`
	OverriddenBy  *string           `jsonapi:"attr,overriddenBy"`
	CreatedBy     *string           `jsonapi:"attr,createdBy"`
	CreatedDate   *time.Time        `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy     *string           `jsonapi:"attr,updatedBy"`
	UpdatedDate   *time.Time        `jsonapi:"attr,updatedDate,rfc3339"`
	Evaluation    *PolicyEvaluation `jsonapi:"relation,evaluation,omitempty"`
}

// PolicyOverrideService handles communication with the policy override related
// methods of the Terrakube API.
type PolicyOverrideService struct {
	crudService[PolicyOverride]
}

// Get retrieves a single policy override by ID.
// It returns a *ValidationError if orgID, jobID, policyEvaluationID, or policyOverrideID is empty and a *APIError on server errors.
func (s *PolicyOverrideService) Get(ctx context.Context, orgID, jobID, policyEvaluationID, policyOverrideID string) (*PolicyOverride, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("policyEvaluationID", policyEvaluationID); err != nil {
		return nil, err
	}
	if err := validateID("policyOverrideID", policyOverrideID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "policyEvaluation", policyEvaluationID, "override", policyOverrideID)
	return s.get(ctx, path)
}

// Create creates a new policy override.
// It returns a *ValidationError if orgID, jobID, or policyEvaluationID is empty and a *APIError on server errors.
func (s *PolicyOverrideService) Create(ctx context.Context, orgID, jobID, policyEvaluationID string, entity *PolicyOverride) (*PolicyOverride, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("policyEvaluationID", policyEvaluationID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "policyEvaluation", policyEvaluationID, "override")
	return s.create(ctx, path, entity)
}

// CreateFields creates a new policy override, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID, jobID, or policyEvaluationID is empty and a *APIError on server errors.
func (s *PolicyOverrideService) CreateFields(ctx context.Context, orgID, jobID, policyEvaluationID string, p Patch) (*PolicyOverride, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("policyEvaluationID", policyEvaluationID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "policyEvaluation", policyEvaluationID, "override")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing policy override. The policy override's ID field must be set.
// It returns a *ValidationError if orgID, jobID, policyEvaluationID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *PolicyOverrideService) Update(ctx context.Context, orgID, jobID, policyEvaluationID string, entity *PolicyOverride) (*PolicyOverride, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("policyEvaluationID", policyEvaluationID); err != nil {
		return nil, err
	}
	if err := validateID("policyOverrideID", entity.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "policyEvaluation", policyEvaluationID, "override", entity.ID)
	return s.update(ctx, path, entity)
}

// UpdateFields modifies only the attributes and relationships set in p on the policy override
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, jobID, policyEvaluationID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *PolicyOverrideService) UpdateFields(ctx context.Context, orgID, jobID, policyEvaluationID, id string, p Patch) (*PolicyOverride, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("policyEvaluationID", policyEvaluationID); err != nil {
		return nil, err
	}
	if err := validateID("policyOverrideID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "policyEvaluation", policyEvaluationID, "override", id)
	return s.updateFields(ctx, path, id, p)
}

// Apply overrides a soft policy failure through the server's policy-check
// action. The server authorizes the user and assigns the actor and timestamp.
func (s *PolicyOverrideService) Apply(ctx context.Context, orgID, jobID, evaluationID, justification string) (*PolicyOverride, error) {
	if strings.TrimSpace(justification) == "" {
		return nil, &ValidationError{Field: "justification", Message: "must not be blank"}
	}
	// The action only takes an evaluation ID. Check its parent path first.
	evaluation, err := s.client.PolicyEvaluations.Get(ctx, orgID, jobID, evaluationID)
	if err != nil {
		return nil, err
	}
	if evaluation.ID != evaluationID {
		return nil, fmt.Errorf("unexpected evaluation ID %q", evaluation.ID)
	}
	if evaluation.Override != nil && evaluation.Override.ID != "" {
		return nil, fmt.Errorf("evaluation %s already has an override", evaluationID)
	}
	req, err := s.client.requestRaw(ctx, http.MethodPost, "/remote/tfe/v2/policy-checks/"+evaluationID+"/actions/override", map[string]string{"justification": justification})
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.api+json")
	if _, err = s.client.doRaw(req, nil); err != nil {
		return nil, err
	}
	path := s.client.apiPath("organization", orgID, "job", jobID, "policyEvaluation", evaluationID, "override")
	result, err := s.get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("override accepted but readback failed: %w", err)
	}
	return result, nil
}
