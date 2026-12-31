package terrakube_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func newTestCollectionReference() *terrakube.CollectionReference {
	return &terrakube.CollectionReference{
		ID:          "ref-1",
		Description: new("test reference"),
	}
}

func TestCollectionReferenceService_CreateScopes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		ref  terrakube.CollectionReference
		data string
	}{
		{
			name: "legacy workspace",
			ref:  terrakube.CollectionReference{Workspace: &terrakube.Workspace{ID: "ws-1"}},
			data: `{"type":"reference","attributes":{"description":"link"},
				"relationships":{"workspace":{"data":{"type":"workspace","id":"ws-1"}}}}`,
		},
		{
			name: "workspace",
			ref:  terrakube.CollectionReference{Scope: new(terrakube.CollectionReferenceScopeWorkspace), Workspace: &terrakube.Workspace{ID: "ws-1"}},
			data: `{"type":"reference","attributes":{"description":"link","scope":"WORKSPACE"},
				"relationships":{"workspace":{"data":{"type":"workspace","id":"ws-1"}}}}`,
		},
		{
			name: "project",
			ref:  terrakube.CollectionReference{Scope: new(terrakube.CollectionReferenceScopeProject), Project: &terrakube.Project{ID: "pr-1"}},
			data: `{"type":"reference","attributes":{"description":"link","scope":"PROJECT"},
				"relationships":{"project":{"data":{"type":"project","id":"pr-1"}}}}`,
		},
		{
			name: "organization",
			ref:  terrakube.CollectionReference{Scope: new(terrakube.CollectionReferenceScopeOrganization)},
			data: `{"type":"reference","attributes":{"description":"link","scope":"ORGANIZATION"}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tc.ref.Description = new("link")
			var want map[string]any
			if err := json.Unmarshal([]byte(tc.data), &want); err != nil {
				t.Fatal(err)
			}
			srv := testutil.NewServer(t)
			srv.HandleFunc("POST /api/v1/organization/org-1/collection/col-1/reference", func(w http.ResponseWriter, r *http.Request) {
				// Missing fields must stay absent. Even an explicit null would break older servers.
				if got := decodeDocument(t, r)["data"]; !reflect.DeepEqual(got, want) {
					t.Errorf("data = %v, want %v", got, want)
				}
				want["id"] = "ref-1"
				w.Header().Set("Content-Type", "application/vnd.api+json")
				w.WriteHeader(http.StatusCreated)
				if err := json.NewEncoder(w).Encode(map[string]any{"data": want}); err != nil {
					t.Error(err)
				}
			})

			client := newTestClient(t, srv)
			got, err := client.CollectionReferences.Create(t.Context(), "org-1", "col-1", &tc.ref)
			if err != nil {
				t.Fatal(err)
			}
			tc.ref.ID = "ref-1"
			if !reflect.DeepEqual(got, &tc.ref) {
				t.Errorf("created = %+v, want %+v", got, tc.ref)
			}
		})
	}
}

func TestCollectionReferenceService_CreateFieldsProject(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("POST /api/v1/organization/org-1/collection/col-1/reference", func(w http.ResponseWriter, r *http.Request) {
		var want map[string]any
		err := json.Unmarshal([]byte(`{"data":{"type":"reference","attributes":{"scope":"PROJECT"},
			"relationships":{"project":{"data":{"type":"project","id":"pr-1"}}}}}`), &want)
		if err != nil {
			t.Error(err)
			return
		}
		if got := decodeDocument(t, r); !reflect.DeepEqual(got, want) {
			t.Errorf("sparse create = %v, want %v", got, want)
		}
		testutil.WriteJSONAPI(t, w, http.StatusCreated, &terrakube.CollectionReference{
			ID: "ref-1", Scope: new("PROJECT"), Project: &terrakube.Project{ID: "pr-1"},
		})
	})

	refs := newTestClient(t, srv).CollectionReferences
	got, err := refs.CreateFields(t.Context(), "org-1", "col-1", terrakube.Patch{
		Attributes:    map[string]any{"scope": terrakube.CollectionReferenceScopeProject},
		Relationships: map[string]terrakube.Relationship{"project": {Type: "project", ID: new("pr-1")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "ref-1" || got.Scope == nil || *got.Scope != "PROJECT" || got.Project == nil || got.Project.ID != "pr-1" || got.Workspace != nil {
		t.Errorf("unexpected project reference: %+v", got)
	}
}

func TestCollectionReferenceService_ListScopes(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	list := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, err := w.Write([]byte(`{"data":[
            {"type":"reference","id":"r1","attributes":{"scope":"WORKSPACE"},"relationships":{"workspace":{"data":{"type":"workspace","id":"ws-1"}}}},
            {"type":"reference","id":"r2","attributes":{"scope":"PROJECT"},"relationships":{"project":{"data":{"type":"project","id":"pr-1"}}}},
            {"type":"reference","id":"r3","attributes":{"scope":"ORGANIZATION"}}
        ]}`))
		if err != nil {
			t.Error(err)
		}
	}
	srv.HandleFunc("GET /api/v1/organization/org-1/collection/col-1/reference", list)
	srv.HandleFunc("GET /api/v1/reference", list)
	want := []*terrakube.CollectionReference{
		{ID: "r1", Scope: new(terrakube.CollectionReferenceScopeWorkspace), Workspace: &terrakube.Workspace{ID: "ws-1"}},
		{ID: "r2", Scope: new(terrakube.CollectionReferenceScopeProject), Project: &terrakube.Project{ID: "pr-1"}},
		{ID: "r3", Scope: new(terrakube.CollectionReferenceScopeOrganization)},
	}

	refs := newTestClient(t, srv).CollectionReferences
	nested, err := refs.List(t.Context(), "org-1", "col-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	top, err := refs.ListTopLevel(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(nested, want) || !reflect.DeepEqual(top, want) {
		t.Error("expected workspace, project and organization targets on both list endpoints")
	}
}

func TestCollectionReferenceService_UpdateDescriptionKeepsProject(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("PATCH /api/v1/reference/ref-1", func(w http.ResponseWriter, r *http.Request) {
		want := map[string]any{"type": "reference", "id": "ref-1", "attributes": map[string]any{"description": "new"}}
		if got := decodeDocument(t, r)["data"]; !reflect.DeepEqual(got, want) {
			t.Errorf("description patch = %v, want %v", got, want)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	want := &terrakube.CollectionReference{
		ID: "ref-1", Description: new("new"),
		Scope:      new(terrakube.CollectionReferenceScopeProject),
		Project:    &terrakube.Project{ID: "pr-1"},
		Collection: &terrakube.Collection{ID: "col-1"},
	}
	srv.HandleFunc("GET /api/v1/reference/ref-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, want)
	})
	refs := newTestClient(t, srv).CollectionReferences
	got, err := refs.UpdateFields(t.Context(), "ref-1", terrakube.Patch{Attributes: map[string]any{"description": "new"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("refreshed reference = %+v, want %+v", got, want)
	}
}

// --- List ---

func TestCollectionReferenceService_List(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/collection/col-1/reference", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.CollectionReference{newTestCollectionReference()})
	})

	client := newTestClient(t, srv)
	refs, err := client.CollectionReferences.List(context.Background(), "org-1", "col-1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refs) != 1 {
		t.Fatalf("got %d references, want 1", len(refs))
	}
	if refs[0].ID != "ref-1" {
		t.Errorf("ID = %q, want %q", refs[0].ID, "ref-1")
	}
}

func TestCollectionReferenceService_List_WithFilter(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/org-1/collection/col-1/reference", func(w http.ResponseWriter, r *http.Request) {
		filter := r.URL.Query().Get("filter[reference]")
		if filter == "" {
			t.Error("expected filter query parameter")
		}
		testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.CollectionReference{})
	})

	client := newTestClient(t, srv)
	_, err := client.CollectionReferences.List(context.Background(), "org-1", "col-1", &terrakube.ListOptions{Filter: "id==ref-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCollectionReferenceService_List_EmptyOrgID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	_, err := client.CollectionReferences.List(context.Background(), "", "col-1", nil)
	assertValidationError(t, err, "organizationID")
}

func TestCollectionReferenceService_List_EmptyCollectionID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	_, err := client.CollectionReferences.List(context.Background(), "org-1", "", nil)
	assertValidationError(t, err, "collectionID")
}

// --- Get (flat endpoint) ---

func TestCollectionReferenceService_Get(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/reference/ref-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, newTestCollectionReference())
	})

	client := newTestClient(t, srv)
	ref, err := client.CollectionReferences.Get(context.Background(), "ref-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.ID != "ref-1" {
		t.Errorf("ID = %q, want %q", ref.ID, "ref-1")
	}
	if ref.Description == nil || *ref.Description != "test reference" {
		t.Errorf("Description = %v, want %q", ref.Description, "test reference")
	}
}

func TestCollectionReferenceService_Get_NotFound(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/reference/missing", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusNotFound, "reference not found")
	})

	client := newTestClient(t, srv)
	_, err := client.CollectionReferences.Get(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for 404")
	}
	if !terrakube.IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestCollectionReferenceService_Get_EmptyID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	_, err := client.CollectionReferences.Get(context.Background(), "")
	assertValidationError(t, err, "referenceID")
}

// --- Create ---

func TestCollectionReferenceService_Create(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("POST /api/v1/organization/org-1/collection/col-1/reference", func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); ct != "application/vnd.api+json" {
			t.Errorf("Content-Type = %q, want %q", ct, "application/vnd.api+json")
		}
		testutil.WriteJSONAPI(t, w, http.StatusCreated, newTestCollectionReference())
	})

	client := newTestClient(t, srv)
	ref, err := client.CollectionReferences.Create(context.Background(), "org-1", "col-1", &terrakube.CollectionReference{
		Description: new("new ref"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.ID != "ref-1" {
		t.Errorf("ID = %q, want %q", ref.ID, "ref-1")
	}
}

func TestCollectionReferenceService_Create_EmptyOrgID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	_, err := client.CollectionReferences.Create(context.Background(), "", "col-1", &terrakube.CollectionReference{})
	assertValidationError(t, err, "organizationID")
}

func TestCollectionReferenceService_Create_EmptyCollectionID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	_, err := client.CollectionReferences.Create(context.Background(), "org-1", "", &terrakube.CollectionReference{})
	assertValidationError(t, err, "collectionID")
}

// --- Update (flat endpoint) ---

func TestCollectionReferenceService_Update(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("PATCH /api/v1/reference/ref-1", func(w http.ResponseWriter, _ *http.Request) {
		updated := newTestCollectionReference()
		desc := "updated desc"
		updated.Description = &desc
		testutil.WriteJSONAPI(t, w, http.StatusOK, updated)
	})

	client := newTestClient(t, srv)
	desc := "updated desc"
	ref, err := client.CollectionReferences.Update(context.Background(), &terrakube.CollectionReference{
		ID:          "ref-1",
		Description: &desc,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ref.Description == nil || *ref.Description != "updated desc" {
		t.Errorf("Description = %v, want %q", ref.Description, "updated desc")
	}
}

func TestCollectionReferenceService_Update_EmptyReferenceID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	_, err := client.CollectionReferences.Update(context.Background(), &terrakube.CollectionReference{ID: ""})
	assertValidationError(t, err, "referenceID")
}

// --- Delete (flat endpoint) ---

func TestCollectionReferenceService_Delete(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("DELETE /api/v1/reference/ref-1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, srv)
	err := client.CollectionReferences.Delete(context.Background(), "ref-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCollectionReferenceService_Delete_EmptyID(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	client := newTestClient(t, srv)

	err := client.CollectionReferences.Delete(context.Background(), "")
	assertValidationError(t, err, "referenceID")
}

func TestCollectionReferenceService_Delete_ServerError(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("DELETE /api/v1/reference/ref-1", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteError(t, w, http.StatusInternalServerError, "server error")
	})

	client := newTestClient(t, srv)
	err := client.CollectionReferences.Delete(context.Background(), "ref-1")
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
}

// --- Auth ---

func TestCollectionReferenceService_AuthHeader(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/reference/ref-1", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-token" {
			t.Errorf("Authorization = %q, want %q", auth, "Bearer test-token")
		}
		testutil.WriteJSONAPI(t, w, http.StatusOK, newTestCollectionReference())
	})

	client := newTestClient(t, srv)
	_, _ = client.CollectionReferences.Get(context.Background(), "ref-1")
}

func TestCollectionReferenceService_CreateFields(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	handleCreateFields(t, srv, "/api/v1/organization/org-1/collection/collection-1/reference", "reference")

	got, err := newTestClient(t, srv).CollectionReferences.CreateFields(context.Background(), "org-1", "collection-1", testPatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != "new-1" {
		t.Errorf("ID = %q, want %q", got.ID, "new-1")
	}
}

func TestCollectionReferenceService_CreateFields_EmptyID(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, testutil.NewServer(t))
	_, err := client.CollectionReferences.CreateFields(context.Background(), "", "collection-1", testPatch)
	assertValidationError(t, err, "organizationID")
	_, err = client.CollectionReferences.CreateFields(context.Background(), "org-1", "", testPatch)
	assertValidationError(t, err, "collectionID")
}

func TestCollectionReferenceService_UpdateFields(t *testing.T) {
	t.Parallel()

	srv := testutil.NewServer(t)
	handleUpdateFields(t, srv, "/api/v1/reference/id-1", "reference")

	got, err := newTestClient(t, srv).CollectionReferences.UpdateFields(context.Background(), "id-1", testPatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != "id-1" {
		t.Errorf("ID = %q, want %q", got.ID, "id-1")
	}
}

func TestCollectionReferenceService_UpdateFields_EmptyID(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, testutil.NewServer(t))
	_, err := client.CollectionReferences.UpdateFields(context.Background(), "", testPatch)
	assertValidationError(t, err, "referenceID")
}
