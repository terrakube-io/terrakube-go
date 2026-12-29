package terrakube_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func newTestProviderDocumentationPage() *terrakube.ProviderDocumentationPage {
	return &terrakube.ProviderDocumentationPage{
		ID:      "providerdocumentationpage-1",
		Content: new("test-content"),
	}
}

func TestProviderDocumentationPageService_List(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/documentation-1/page", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.ProviderDocumentationPage{newTestProviderDocumentationPage()})
	})

	client := newTestClient(t, srv)

	items, err := client.ProviderDocumentationPages.List(context.Background(), "org-1", "provider-1", "version-1", "documentation-1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].ID != "providerdocumentationpage-1" {
		t.Errorf("ID = %q, want %q", items[0].ID, "providerdocumentationpage-1")
	}
}

func TestProviderDocumentationPageService_List_WithFilter(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/documentation-1/page", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("filter[provider_documentation_page]"); got != "id==x" {
			t.Errorf("filter[provider_documentation_page] = %q, want %q", got, "id==x")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.ProviderDocumentationPage{})
	})

	client := newTestClient(t, srv)

	if _, err := client.ProviderDocumentationPages.List(context.Background(), "org-1", "provider-1", "version-1", "documentation-1", &terrakube.ListOptions{Filter: "id==x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProviderDocumentationPageService_List_ServerError(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/documentation-1/page", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusInternalServerError, "internal error")
	})

	client := newTestClient(t, srv)

	_, err := client.ProviderDocumentationPages.List(context.Background(), "org-1", "provider-1", "version-1", "documentation-1", nil)
	apiErr, ok := errors.AsType[*terrakube.APIError](err)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusInternalServerError)
	}
}

func TestProviderDocumentationPageService_List_EmptyOrganizationID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err := client.ProviderDocumentationPages.List(context.Background(), "", "provider-1", "version-1", "documentation-1", nil)
	assertValidationError(t, err, "organizationID")
}

func TestProviderDocumentationPageService_List_EmptyVersionID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err := client.ProviderDocumentationPages.List(context.Background(), "org-1", "provider-1", "", "documentation-1", nil)
	assertValidationError(t, err, "versionID")
}

func TestProviderDocumentationPageService_List_EmptyDocumentationID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err := client.ProviderDocumentationPages.List(context.Background(), "org-1", "provider-1", "version-1", "", nil)
	assertValidationError(t, err, "documentationID")
}

func TestProviderDocumentationPageService_Get(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/documentation-1/page/providerdocumentationpage-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, newTestProviderDocumentationPage())
	})

	client := newTestClient(t, srv)

	item, err := client.ProviderDocumentationPages.Get(context.Background(), "org-1", "provider-1", "version-1", "documentation-1", "providerdocumentationpage-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != "providerdocumentationpage-1" {
		t.Errorf("ID = %q, want %q", item.ID, "providerdocumentationpage-1")
	}
	if item.Content == nil || *item.Content != "test-content" {
		t.Errorf("Content = %v, want %q", item.Content, "test-content")
	}
}

func TestProviderDocumentationPageService_Get_NotFound(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/documentation-1/page/providerdocumentationpage-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusNotFound, "not found")
	})

	client := newTestClient(t, srv)

	_, err := client.ProviderDocumentationPages.Get(context.Background(), "org-1", "provider-1", "version-1", "documentation-1", "providerdocumentationpage-1")
	if !terrakube.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestProviderDocumentationPageService_Get_EmptyIDs(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err0 := client.ProviderDocumentationPages.Get(context.Background(), "", "provider-1", "version-1", "documentation-1", "providerdocumentationpage-1")
	assertValidationError(t, err0, "organizationID")

	_, err1 := client.ProviderDocumentationPages.Get(context.Background(), "org-1", "provider-1", "", "documentation-1", "providerdocumentationpage-1")
	assertValidationError(t, err1, "versionID")

	_, err2 := client.ProviderDocumentationPages.Get(context.Background(), "org-1", "provider-1", "version-1", "", "providerdocumentationpage-1")
	assertValidationError(t, err2, "documentationID")

	_, err := client.ProviderDocumentationPages.Get(context.Background(), "org-1", "provider-1", "version-1", "documentation-1", "")
	assertValidationError(t, err, "providerDocumentationPageID")
}
