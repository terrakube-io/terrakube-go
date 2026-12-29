package terrakube

import (
	"context"
	"time"
)

// Webhook represents a workspace webhook (v1 flat format).
type Webhook struct {
	ID           string          `jsonapi:"primary,webhook"`
	RemoteHookID string          `jsonapi:"attr,remoteHookId"`
	CreatedBy    *string         `jsonapi:"attr,createdBy"`
	CreatedDate  *time.Time      `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy    *string         `jsonapi:"attr,updatedBy"`
	UpdatedDate  *time.Time      `jsonapi:"attr,updatedDate,rfc3339"`
	MigratedV2   bool            `jsonapi:"attr,migratedV2"`
	SyncError    *string         `jsonapi:"attr,syncError,omitempty"` // set by the server; a create request must not mention it
	Events       []*WebhookEvent `jsonapi:"relation,events,omitempty"`
	Workspace    *Workspace      `jsonapi:"relation,workspace,omitempty"`
}

// WebhookEvent represents a webhook event entity.
type WebhookEvent struct {
	PRApplyRequirement *string    `jsonapi:"attr,prApplyRequirement,omitempty"`
	ID                 string     `jsonapi:"primary,webhook_event"`
	Branch             string     `jsonapi:"attr,branch"`
	CreatedBy          string     `jsonapi:"attr,createdBy"`
	CreatedDate        *time.Time `jsonapi:"attr,createdDate,rfc3339"`
	Event              string     `jsonapi:"attr,event"`
	Path               string     `jsonapi:"attr,path"`
	PathType           string     `jsonapi:"attr,pathType,omitempty"`
	Priority           int32      `jsonapi:"attr,priority"`
	TemplateID         string     `jsonapi:"attr,templateId"`
	PRWorkflowEnabled  bool       `jsonapi:"attr,prWorkflowEnabled,omitempty"`
	PRApplyEnabled     bool       `jsonapi:"attr,prApplyEnabled,omitempty"`
	UpdatedBy          string     `jsonapi:"attr,updatedBy"`
	UpdatedDate        *time.Time `jsonapi:"attr,updatedDate,rfc3339"`
	Webhook            *Webhook   `jsonapi:"relation,webhook,omitempty"`
}

// WebhookService handles communication with the webhook related methods
// of the Terrakube API.
type WebhookService struct {
	crudService[Webhook]
}

// WebhookEventService handles communication with the webhook event related
// methods of the Terrakube API.
type WebhookEventService struct {
	crudService[WebhookEvent]
}

// List returns the webhook of a workspace. A workspace has at most one, so the
// result holds zero or one element, and the server ignores opts.Filter here.
// It returns a *ValidationError if orgID or workspaceID is empty and a *APIError on server errors.
func (s *WebhookService) List(ctx context.Context, orgID, workspaceID string, opts *ListOptions) ([]*Webhook, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook")
	return s.list(ctx, path, opts)
}

// Get retrieves a single webhook by ID.
// It returns a *ValidationError if orgID, workspaceID, or webhookID is empty and a *APIError on server errors.
func (s *WebhookService) Get(ctx context.Context, orgID, workspaceID, webhookID string) (*Webhook, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID)
	return s.get(ctx, path)
}

// Create creates a new webhook for a workspace.
// It returns a *ValidationError if orgID or workspaceID is empty and a *APIError on server errors.
func (s *WebhookService) Create(ctx context.Context, orgID, workspaceID string, webhook *Webhook) (*Webhook, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook")
	return s.create(ctx, path, webhook)
}

// CreateFields creates a new webhook for a workspace, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID or workspaceID is empty and a *APIError on server errors.
func (s *WebhookService) CreateFields(ctx context.Context, orgID, workspaceID string, p Patch) (*Webhook, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing webhook. The webhook's ID field must be set.
// It returns a *ValidationError if orgID, workspaceID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *WebhookService) Update(ctx context.Context, orgID, workspaceID string, webhook *Webhook) (*Webhook, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhook.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhook.ID)
	return s.update(ctx, path, webhook)
}

// UpdateFields modifies only the attributes and relationships set in p on the webhook
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, workspaceID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *WebhookService) UpdateFields(ctx context.Context, orgID, workspaceID, id string, p Patch) (*Webhook, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a webhook.
// It returns a *ValidationError if orgID, workspaceID, or webhookID is empty and a *APIError on server errors.
func (s *WebhookService) Delete(ctx context.Context, orgID, workspaceID, webhookID string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID)
	return s.del(ctx, path)
}

// List returns all events for a webhook.
// It returns a *ValidationError if orgID, workspaceID, or webhookID is empty and a *APIError on server errors.
func (s *WebhookEventService) List(ctx context.Context, orgID, workspaceID, webhookID string, opts *ListOptions) ([]*WebhookEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events")
	return s.list(ctx, path, opts)
}

// Get retrieves a single webhook event by ID.
// It returns a *ValidationError if orgID, workspaceID, webhookID, or eventID is empty and a *APIError on server errors.
func (s *WebhookEventService) Get(ctx context.Context, orgID, workspaceID, webhookID, eventID string) (*WebhookEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}
	if err := validateID("eventID", eventID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events", eventID)
	return s.get(ctx, path)
}

// Create creates a new webhook event.
// It returns a *ValidationError if orgID, workspaceID, or webhookID is empty and a *APIError on server errors.
func (s *WebhookEventService) Create(ctx context.Context, orgID, workspaceID, webhookID string, event *WebhookEvent) (*WebhookEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events")
	return s.create(ctx, path, event)
}

// CreateFields creates a new webhook event, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID, workspaceID, or webhookID is empty and a *APIError on server errors.
func (s *WebhookEventService) CreateFields(ctx context.Context, orgID, workspaceID, webhookID string, p Patch) (*WebhookEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing webhook event. The webhook event's ID field must be set.
// It returns a *ValidationError if orgID, workspaceID, webhookID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *WebhookEventService) Update(ctx context.Context, orgID, workspaceID, webhookID string, event *WebhookEvent) (*WebhookEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}
	if err := validateID("eventID", event.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events", event.ID)
	return s.update(ctx, path, event)
}

// UpdateFields modifies only the attributes and relationships set in p on the webhook event
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, workspaceID, webhookID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *WebhookEventService) UpdateFields(ctx context.Context, orgID, workspaceID, webhookID, id string, p Patch) (*WebhookEvent, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return nil, err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return nil, err
	}
	if err := validateID("eventID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes a webhook event.
// It returns a *ValidationError if orgID, workspaceID, webhookID, or eventID is empty and a *APIError on server errors.
func (s *WebhookEventService) Delete(ctx context.Context, orgID, workspaceID, webhookID, eventID string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("workspaceID", workspaceID); err != nil {
		return err
	}
	if err := validateID("webhookID", webhookID); err != nil {
		return err
	}
	if err := validateID("eventID", eventID); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "workspace", workspaceID, "webhook", webhookID, "events", eventID)
	return s.del(ctx, path)
}

// GetByID retrieves a webhook by its ID alone, from the top-level /webhook/{id} path,
// for callers that do not know its parent resources.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *WebhookService) GetByID(ctx context.Context, id string) (*Webhook, error) {
	if err := validateID("webhookID", id); err != nil {
		return nil, err
	}

	return s.get(ctx, s.client.apiPath("webhook", id))
}

// GetByID retrieves a webhook event by its ID alone, from the top-level /webhook_event/{id} path,
// for callers that do not know its parent resources.
// It returns a *ValidationError if id is empty and a *APIError on server errors.
func (s *WebhookEventService) GetByID(ctx context.Context, id string) (*WebhookEvent, error) {
	if err := validateID("eventID", id); err != nil {
		return nil, err
	}

	return s.get(ctx, s.client.apiPath("webhook_event", id))
}

// ListTopLevel lists webhook resources accessible to the caller across all parents.
func (s *WebhookService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*Webhook, error) {
	path := s.client.apiPath("webhook")
	return s.list(ctx, path, opts)
}

// ListTopLevel lists webhook_event resources accessible to the caller across all parents.
func (s *WebhookEventService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*WebhookEvent, error) {
	path := s.client.apiPath("webhook_event")
	return s.list(ctx, path, opts)
}
