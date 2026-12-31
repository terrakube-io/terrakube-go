package terrakube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

// Parsing a timestamp as time.Time truncates fractions beyond nine digits.
// Check the supplied digits before discarding any precision.
var nonZeroExpiryFraction = regexp.MustCompile(`[.,]0*[1-9]`)

// A successful POST on a server which ignores resourceAddress must never
// activate a rule-wide exemption. Keep the first write expired until a
// separate read confirms what was stored. Preserve the usual CRUD
// path for older callers, including sparse writes that omit the address.
func (s *PolicyExemptionService) saveExemption(ctx context.Context, path, id string, entity *PolicyExemption, p Patch) (*PolicyExemption, error) {
	write := func() (*PolicyExemption, error) {
		switch {
		case entity != nil && id == "":
			return s.create(ctx, path, entity)
		case entity != nil:
			return s.update(ctx, path, entity)
		case id == "":
			return s.createFields(ctx, path, p)
		default:
			return s.updateFields(ctx, path, id, p)
		}
	}

	raw := p.Attributes["resourceAddress"]
	if entity != nil {
		raw = entity.ResourceAddress
	}
	if ptr, ok := raw.(*string); ok {
		if ptr == nil {
			return write()
		}
		raw = *ptr
	}
	if raw == nil {
		return write()
	}
	address, ok := raw.(string)
	if !ok || address == "" || strings.TrimSpace(address) != address || strings.ContainsFunc(address, unicode.IsControl) || len(utf16.Encode([]rune(address))) > 512 {
		return nil, &ValidationError{Field: "resourceAddress", Message: "must be a non-empty exact address of up to 512 characters without control characters or surrounding whitespace"}
	}

	// Elide returns expiresAt at whole-second precision. Check the requested
	// expiry before staging anything, including when the address is unchanged.
	var expiry *time.Time
	var fractional bool
	value, supplied := p.Attributes["expiresAt"]
	if entity != nil {
		expiry = entity.ExpiresAt
		fractional = expiry != nil && expiry.Nanosecond() != 0
	} else if supplied {
		b, err := json.Marshal(value)
		if err != nil || json.Unmarshal(b, &expiry) != nil {
			return nil, &ValidationError{Field: "expiresAt", Message: "must be an RFC3339 timestamp or null"}
		}
		fractional = nonZeroExpiryFraction.Match(b)
	}
	if fractional {
		return nil, &ValidationError{Field: "expiresAt", Message: "use whole seconds when setting a resource address"}
	}

	before, err := s.checkAddressSupport(ctx, path, id)
	if err != nil {
		return nil, err
	}
	if before.ResourceAddress != nil && *before.ResourceAddress == address {
		return write()
	}

	expired := time.Unix(0, 0).UTC()
	if entity != nil {
		staged := *entity
		staged.ExpiresAt = &expired
		entity = &staged
	} else {
		// An omitted sparse expiry inherits the previous value. Null clears it.
		if !supplied {
			expiry = before.ExpiresAt
		}
		p.Attributes = maps.Clone(p.Attributes)
		p.Attributes["resourceAddress"] = address
		p.Attributes["expiresAt"] = expired
	}
	created := id == ""
	if created {
		saved, err := write()
		if err != nil {
			return nil, err
		}
		id = saved.ID
		if err := validateID("policyExemptionID", id); err != nil {
			return nil, err
		}
		path = s.client.apiPath("policy_exemption", id)
	} else if err := s.patchRestriction(ctx, path, id, entity, p); err != nil {
		return nil, err
	}

	// Neither a POST echo nor a PATCH fallback is proof of the stored scope.
	stored, err := s.get(ctx, path)
	if err != nil || stored.ID != id || stored.ResourceAddress == nil || *stored.ResourceAddress != address ||
		stored.ExpiresAt == nil || !stored.ExpiresAt.Equal(expired) {
		return nil, s.rejectUnverified(ctx, path, created, err)
	}

	// Send both fields together so a change between the two requests cannot
	// turn an expiry-only PATCH into activation of another address.
	restore := Patch{Attributes: map[string]any{"expiresAt": expiry, "resourceAddress": address}}
	if err := s.patchRestriction(ctx, path, id, nil, restore); err != nil {
		return nil, s.rejectUnverified(ctx, path, created, err)
	}
	activated, err := s.get(ctx, path)
	if err != nil || activated.ID != id || activated.ResourceAddress == nil || *activated.ResourceAddress != address ||
		!sameExpiry(activated.ExpiresAt, expiry) {
		if !created {
			// Never delete a pre-existing exemption, even after a failed check.
			revoke := Patch{Attributes: map[string]any{"expiresAt": expired}}
			if stop := s.patchRestriction(ctx, path, id, nil, revoke); stop != nil {
				return nil, fmt.Errorf("could not verify or expire the existing policy exemption: %w", stop)
			}
		}
		return nil, s.rejectUnverified(ctx, path, created, err)
	}
	return activated, nil
}

func sameExpiry(got, want *time.Time) bool {
	return (got == nil && want == nil) || (got != nil && want != nil && got.Equal(*want))
}

// The generic PATCH reads back a 204 and can return the sent fields on 404.
// Here the caller needs exactly one independent GET of the persisted row.
func (s *PolicyExemptionService) patchRestriction(ctx context.Context, path, id string, entity *PolicyExemption, p Patch) error {
	var req *http.Request
	var err error
	if entity != nil {
		req, err = s.client.request(ctx, http.MethodPatch, path, entity)
	} else {
		res, failure := p.resource("policy_exemption", id)
		if failure != nil {
			return failure
		}
		req, err = s.client.requestDocument(ctx, http.MethodPatch, path, res)
	}
	if err != nil {
		return err
	}
	_, err = s.client.do(req, nil)
	return err
}

// Elide rejects an unknown sparse field before any mutation. Use an exact ID
// filter on create to avoid retrieving every exemption. On update also read
// the stored expiry so an omitted value survives a change of address.
func (s *PolicyExemptionService) checkAddressSupport(ctx context.Context, path, id string) (*PolicyExemption, error) {
	query := url.Values{"fields[policy_exemption]": {"resourceAddress,expiresAt"}}
	current := new(PolicyExemption)
	if id == "" {
		query.Set("filter[policy_exemption]", "id==00000000-0000-0000-0000-000000000000")
		_, _, err := s.listPage(ctx, path, query)
		return current, err
	}
	req, err := s.client.requestWithQuery(ctx, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	if _, err := s.client.do(req, current); err != nil {
		return nil, err
	}
	if current.ID != id {
		return nil, errors.New("cannot verify the policy exemption before changing its address")
	}
	return current, nil
}

func (s *PolicyExemptionService) rejectUnverified(ctx context.Context, path string, created bool, cause error) error {
	failure := errors.New("could not verify the policy exemption's resource address and expiry")
	if cause != nil {
		failure = fmt.Errorf("%w: %w", failure, cause)
	}
	if created {
		if err := s.del(ctx, path); err != nil && !IsNotFound(err) {
			return fmt.Errorf("%w: removing the new exemption failed: %w", failure, err)
		}
		return failure
	}
	return fmt.Errorf("%w: check the existing exemption before retrying", failure)
}
