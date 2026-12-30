package terrakube_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/google/jsonapi"
	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func TestProjectDefaults(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/o/project/old", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"old","type":"project","attributes":{"name":"old"}}}`))
	})
	srv.HandleFunc("GET /api/v1/organization/o/project/p", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"p","type":"project","attributes":{"ownerTeam":"owners","landingTab":"teams","defaultTerraformVersion":"1.11.4","defaultTemplate":"t","defaultExecutionMode":"remote","inheritAgent":false},"relationships":{"defaultAgent":{"data":{"type":"agent","id":"a"}}}}}`))
	})
	client := newTestClient(t, srv)
	legacy, err := client.Projects.Get(t.Context(), "o", "old")
	if err != nil || legacy.InheritAgent != nil || legacy.DefaultAgent != nil {
		t.Fatalf("older response: %+v %v", legacy, err)
	}
	p, err := client.Projects.Get(t.Context(), "o", "p")
	if err != nil || p.InheritAgent == nil || *p.InheritAgent || p.DefaultAgent == nil || p.DefaultAgent.ID != "a" || p.OwnerTeam == nil || *p.OwnerTeam != "owners" || p.LandingTab == nil || *p.LandingTab != "teams" || p.DefaultTemplate == nil || *p.DefaultTemplate != "t" || p.DefaultExecutionMode == nil || *p.DefaultExecutionMode != "remote" || p.DefaultTerraformVersion == nil || *p.DefaultTerraformVersion != "1.11.4" {
		t.Fatalf("project defaults: %+v %v", p, err)
	}
}

func TestProjectTagService_List(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/o/project/p/projectTag", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("missing authorization")
		}
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query for project tags: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"data":[{"type":"project_tag","id":"link-1","attributes":{"tagId":"env","value":"prod"}},{"type":"project_tag","id":"link-2","attributes":{"tagId":"team","value":null}}]}`))
	})
	srv.HandleFunc("GET /api/v1/organization/o/project/hidden/projectTag", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) })
	c := newTestClient(t, srv)
	tags, err := c.ProjectTags.List(t.Context(), "o", "p", nil)
	if err != nil || len(tags) != 2 || tags[0].ID != "link-1" || tags[0].TagID != "env" || tags[0].Value == nil || *tags[0].Value != "prod" || tags[1].ID != "link-2" || tags[1].TagID != "team" || tags[1].Value != nil {
		t.Fatalf("tags: %+v %v", tags, err)
	}
	_, err = c.ProjectTags.List(t.Context(), "", "p", nil)
	assertValidationError(t, err, "organizationID")
	_, err = c.ProjectTags.List(t.Context(), "o", "", nil)
	assertValidationError(t, err, "projectID")
	_, err = c.ProjectTags.List(t.Context(), "o", "hidden", nil)
	if !terrakube.IsForbidden(err) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestProjectUpdateFieldsClearsDefaults(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	const path = "/api/v1/organization/o/project/p"
	srv.HandleFunc("PATCH "+path, func(w http.ResponseWriter, r *http.Request) {
		var doc struct {
			Data map[string]any `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
			t.Errorf("decoding patch: %v", err)
			return
		}
		want := map[string]any{
			"type":       "project",
			"id":         "p",
			"attributes": map[string]any{"defaultTerraformVersion": nil},
			"relationships": map[string]any{
				"defaultAgent": map[string]any{"data": nil},
			},
		}
		if !reflect.DeepEqual(doc.Data, want) {
			t.Errorf("data = %v, want %v", doc.Data, want)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	srv.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"type":"project","id":"p","attributes":{"ownerTeam":"owners","defaultTerraformVersion":null},"relationships":{"defaultAgent":{"data":null}}}}`))
	})
	p, err := newTestClient(t, srv).Projects.UpdateFields(t.Context(), "o", "p", terrakube.Patch{
		Attributes:    map[string]any{"defaultTerraformVersion": nil},
		Relationships: map[string]terrakube.Relationship{"defaultAgent": {}},
	})
	if err != nil || p == nil || p.DefaultTerraformVersion != nil || p.DefaultAgent != nil || p.OwnerTeam == nil || *p.OwnerTeam != "owners" {
		t.Fatalf("cleared project defaults: %+v %v", p, err)
	}
}

func TestProjectInheritanceEncoding(t *testing.T) {
	t.Parallel()
	var body bytes.Buffer
	if err := jsonapi.MarshalPayload(&body, &terrakube.Project{}); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(body.Bytes(), []byte("inheritAgent")) {
		t.Fatal("adding optional defaults changed legacy writes")
	}
	body.Reset()
	if err := jsonapi.MarshalPayload(&body, &terrakube.Project{InheritAgent: new(false)}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body.Bytes(), []byte(`"inheritAgent":false`)) {
		t.Fatalf("explicit false missing: %s", body.String())
	}
}
