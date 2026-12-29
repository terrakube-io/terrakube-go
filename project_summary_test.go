package terrakube_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func newTestProjectSummary() *terrakube.ProjectSummary {
	return &terrakube.ProjectSummary{
		ID:          "projectsummary-1",
		Description: new("test-description"),
	}
}

func TestProjectSummaryService_List(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/projectSummary", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.ProjectSummary{newTestProjectSummary()})
	})

	client := newTestClient(t, srv)

	items, err := client.ProjectSummaries.List(context.Background(), "org-1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].ID != "projectsummary-1" {
		t.Errorf("ID = %q, want %q", items[0].ID, "projectsummary-1")
	}
}

func TestProjectSummaryService_List_WithFilter(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/projectSummary", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("filter[project_summary]"); got != "id==x" {
			t.Errorf("filter[project_summary] = %q, want %q", got, "id==x")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.ProjectSummary{})
	})

	client := newTestClient(t, srv)

	if _, err := client.ProjectSummaries.List(context.Background(), "org-1", &terrakube.ListOptions{Filter: "id==x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProjectSummaryService_List_ServerError(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/projectSummary", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusInternalServerError, "internal error")
	})

	client := newTestClient(t, srv)

	_, err := client.ProjectSummaries.List(context.Background(), "org-1", nil)
	apiErr, ok := errors.AsType[*terrakube.APIError](err)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusInternalServerError)
	}
}

func TestProjectSummaryService_List_EmptyOrganizationID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err := client.ProjectSummaries.List(context.Background(), "", nil)
	assertValidationError(t, err, "organizationID")
}

func TestProjectSummaryService_Get(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/projectSummary/projectsummary-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, newTestProjectSummary())
	})

	client := newTestClient(t, srv)

	item, err := client.ProjectSummaries.Get(context.Background(), "org-1", "projectsummary-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != "projectsummary-1" {
		t.Errorf("ID = %q, want %q", item.ID, "projectsummary-1")
	}
	if item.Description == nil || *item.Description != "test-description" {
		t.Errorf("Description = %v, want %q", item.Description, "test-description")
	}
}

func TestProjectSummaryService_Get_NotFound(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/projectSummary/projectsummary-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusNotFound, "not found")
	})

	client := newTestClient(t, srv)

	_, err := client.ProjectSummaries.Get(context.Background(), "org-1", "projectsummary-1")
	if !terrakube.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestProjectSummaryService_Get_EmptyIDs(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err0 := client.ProjectSummaries.Get(context.Background(), "", "projectsummary-1")
	assertValidationError(t, err0, "organizationID")

	_, err := client.ProjectSummaries.Get(context.Background(), "org-1", "")
	assertValidationError(t, err, "projectSummaryID")
}
