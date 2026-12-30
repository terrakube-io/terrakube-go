package terrakube_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func newTestProviderPublishEvent() *terrakube.ProviderPublishEvent {
	return &terrakube.ProviderPublishEvent{
		ID:     "providerpublishevent-1",
		Action: new("test-action"),
	}
}

func TestProviderPublishEventService_List(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/providerPublishEvent", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.ProviderPublishEvent{newTestProviderPublishEvent()})
	})

	client := newTestClient(t, srv)

	items, err := client.ProviderPublishEvents.List(context.Background(), "org-1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].ID != "providerpublishevent-1" {
		t.Errorf("ID = %q, want %q", items[0].ID, "providerpublishevent-1")
	}
}

func TestProviderPublishEventService_List_WithFilter(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/providerPublishEvent", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("filter[provider_publish_event]"); got != "id==x" {
			t.Errorf("filter[provider_publish_event] = %q, want %q", got, "id==x")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.ProviderPublishEvent{})
	})

	client := newTestClient(t, srv)

	if _, err := client.ProviderPublishEvents.List(context.Background(), "org-1", &terrakube.ListOptions{Filter: "id==x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProviderPublishEventService_List_ServerError(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/providerPublishEvent", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusInternalServerError, "internal error")
	})

	client := newTestClient(t, srv)

	_, err := client.ProviderPublishEvents.List(context.Background(), "org-1", nil)
	apiErr, ok := errors.AsType[*terrakube.APIError](err)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusInternalServerError)
	}
}

func TestProviderPublishEventService_List_EmptyOrganizationID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err := client.ProviderPublishEvents.List(context.Background(), "", nil)
	assertValidationError(t, err, "organizationID")
}

func TestProviderPublishEventService_Get(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/providerPublishEvent/providerpublishevent-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, newTestProviderPublishEvent())
	})

	client := newTestClient(t, srv)

	item, err := client.ProviderPublishEvents.Get(context.Background(), "org-1", "providerpublishevent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != "providerpublishevent-1" {
		t.Errorf("ID = %q, want %q", item.ID, "providerpublishevent-1")
	}
	if item.Action == nil || *item.Action != "test-action" {
		t.Errorf("Action = %v, want %q", item.Action, "test-action")
	}
}

func TestProviderPublishEventService_Get_NotFound(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/providerPublishEvent/providerpublishevent-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusNotFound, "not found")
	})

	client := newTestClient(t, srv)

	_, err := client.ProviderPublishEvents.Get(context.Background(), "org-1", "providerpublishevent-1")
	if !terrakube.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestProviderPublishEventService_Get_EmptyIDs(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err0 := client.ProviderPublishEvents.Get(context.Background(), "", "providerpublishevent-1")
	assertValidationError(t, err0, "organizationID")

	_, err := client.ProviderPublishEvents.Get(context.Background(), "org-1", "")
	assertValidationError(t, err, "providerPublishEventID")
}
