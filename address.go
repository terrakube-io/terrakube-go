package terrakube

import (
	"context"
	"time"
)

// Address represents a Terrakube job address resource.
type Address struct {
	ID          string     `jsonapi:"primary,address"`
	Name        string     `jsonapi:"attr,name"`
	CreatedBy   *string    `jsonapi:"attr,createdBy"`
	CreatedDate *time.Time `jsonapi:"attr,createdDate,rfc3339"`
	UpdatedBy   *string    `jsonapi:"attr,updatedBy"`
	UpdatedDate *time.Time `jsonapi:"attr,updatedDate,rfc3339"`
	Job         *Job       `jsonapi:"relation,job,omitempty"`
}

// AddressService handles communication with the job address endpoints.
type AddressService struct {
	crudService[Address]
}

// List returns all addresses for a job.
// It returns a *ValidationError if orgID or jobID is empty and a *APIError on server errors.
func (s *AddressService) List(ctx context.Context, orgID, jobID string, opts *ListOptions) ([]*Address, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address")
	return s.list(ctx, path, opts)
}

// Get returns a single address by ID.
// It returns a *ValidationError if orgID, jobID, or id is empty and a *APIError on server errors.
func (s *AddressService) Get(ctx context.Context, orgID, jobID, id string) (*Address, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("addressID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address", id)
	return s.get(ctx, path)
}

// Create creates a new address for a job.
// It returns a *ValidationError if orgID or jobID is empty and a *APIError on server errors.
func (s *AddressService) Create(ctx context.Context, orgID, jobID string, address *Address) (*Address, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address")
	return s.create(ctx, path, address)
}

// CreateFields creates a new address for a job, sending only the attributes and
// relationships set in p; the server applies its defaults to everything else.
// It returns a *ValidationError if organizationID or jobID is empty and a *APIError on server errors.
func (s *AddressService) CreateFields(ctx context.Context, orgID, jobID string, p Patch) (*Address, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address")
	return s.createFields(ctx, path, p)
}

// Update modifies an existing address. The address's ID field must be set.
// It returns a *ValidationError if orgID, jobID, or the ID is empty and a *APIError on server errors.
// Update sends every attribute of the struct, so start from the result of Get:
// a field left at its zero value overwrites the value on the server.
func (s *AddressService) Update(ctx context.Context, orgID, jobID string, address *Address) (*Address, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("addressID", address.ID); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address", address.ID)
	return s.update(ctx, path, address)
}

// UpdateFields modifies only the attributes and relationships set in p on the address
// with the given id; a Relationship with a nil ID clears that link.
// It returns a *ValidationError if organizationID, jobID, or id is empty or p sets nothing, and a *APIError on server errors.
func (s *AddressService) UpdateFields(ctx context.Context, orgID, jobID, id string, p Patch) (*Address, error) {
	if err := validateID("organizationID", orgID); err != nil {
		return nil, err
	}
	if err := validateID("jobID", jobID); err != nil {
		return nil, err
	}
	if err := validateID("addressID", id); err != nil {
		return nil, err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address", id)
	return s.updateFields(ctx, path, id, p)
}

// Delete removes an address by ID.
// It returns a *ValidationError if orgID, jobID, or id is empty and a *APIError on server errors.
func (s *AddressService) Delete(ctx context.Context, orgID, jobID, id string) error {
	if err := validateID("organizationID", orgID); err != nil {
		return err
	}
	if err := validateID("jobID", jobID); err != nil {
		return err
	}
	if err := validateID("addressID", id); err != nil {
		return err
	}

	path := s.client.apiPath("organization", orgID, "job", jobID, "address", id)
	return s.del(ctx, path)
}

// ListTopLevel lists address resources accessible to the caller across all parents.
func (s *AddressService) ListTopLevel(ctx context.Context, opts *ListOptions) ([]*Address, error) {
	path := s.client.apiPath("address")
	return s.list(ctx, path, opts)
}
