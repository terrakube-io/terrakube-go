package terrakube_test

import (
	"context"
	"net/http"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func newTestProviderDocumentation() *terrakube.ProviderDocumentation {
	return &terrakube.ProviderDocumentation{
		ID:         "providerdocumentation-1",
		Navigation: new("test-navigation"),
	}
}

func TestProviderDocumentationService_Get(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/providerdocumentation-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, newTestProviderDocumentation())
	})

	client := newTestClient(t, srv)

	item, err := client.ProviderDocumentations.Get(context.Background(), "org-1", "provider-1", "version-1", "providerdocumentation-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != "providerdocumentation-1" {
		t.Errorf("ID = %q, want %q", item.ID, "providerdocumentation-1")
	}
	if item.Navigation == nil || *item.Navigation != "test-navigation" {
		t.Errorf("Navigation = %v, want %q", item.Navigation, "test-navigation")
	}
}

func TestProviderDocumentationService_Get_NotFound(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/providerdocumentation-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusNotFound, "not found")
	})

	client := newTestClient(t, srv)

	_, err := client.ProviderDocumentations.Get(context.Background(), "org-1", "provider-1", "version-1", "providerdocumentation-1")
	if !terrakube.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestProviderDocumentationService_Get_EmptyIDs(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	_, err0 := client.ProviderDocumentations.Get(context.Background(), "", "provider-1", "version-1", "providerdocumentation-1")
	assertValidationError(t, err0, "organizationID")

	_, err1 := client.ProviderDocumentations.Get(context.Background(), "org-1", "provider-1", "", "providerdocumentation-1")
	assertValidationError(t, err1, "versionID")

	_, err := client.ProviderDocumentations.Get(context.Background(), "org-1", "provider-1", "version-1", "")
	assertValidationError(t, err, "providerDocumentationID")
}

func TestProviderDocumentationService_Delete(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("DELETE /api/v1/organization/org-1/provider/provider-1/version/version-1/documentation/providerdocumentation-1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, srv)

	if err := client.ProviderDocumentations.Delete(context.Background(), "org-1", "provider-1", "version-1", "providerdocumentation-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProviderDocumentationService_Delete_EmptyID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	err := client.ProviderDocumentations.Delete(context.Background(), "org-1", "provider-1", "version-1", "")
	assertValidationError(t, err, "providerDocumentationID")
}

func TestProviderDocumentationService_Delete_EmptyOrganizationID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	err := client.ProviderDocumentations.Delete(context.Background(), "", "provider-1", "version-1", "providerdocumentation-1")
	assertValidationError(t, err, "organizationID")
}

func TestProviderDocumentationService_Delete_EmptyVersionID(t *testing.T) {
	t.Parallel()

	client := newTestClientFromURL(t, "https://example.com")

	err := client.ProviderDocumentations.Delete(context.Background(), "org-1", "provider-1", "", "providerdocumentation-1")
	assertValidationError(t, err, "versionID")
}
