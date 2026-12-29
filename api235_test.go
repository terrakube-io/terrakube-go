package terrakube_test

import (
	"context"
	"encoding/json"
	tk "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
	"net/http"
	"testing"
)

func TestProjectTagFields(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.HandleFunc("POST /api/v1/organization/o/project/p/projectTag", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data struct {
				Type       string
				Attributes map[string]any
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Data.Type != "project_tag" || body.Data.Attributes["tagId"] != "tag" {
			t.Errorf("unexpected request %v: %v", body, err)
		}
		testutil.WriteJSONAPI(t, w, http.StatusCreated, &tk.ProjectTag{ID: "t", TagID: "tag"})
	})
	c := newTestClient(t, srv)
	tag, err := c.ProjectTags.CreateFields(context.Background(), "o", "p", tk.Patch{Attributes: map[string]any{"tagId": "tag"}})
	if err != nil || tag.TagID != "tag" {
		t.Fatalf("tag %v error %v", tag, err)
	}
}
func TestAnnouncementFalse(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/o/announcement/a", func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteJSONAPI(t, w, http.StatusOK, &tk.Announcement{ID: "a", Active: new(false)})
	})
	a, err := newTestClient(t, srv).Announcements.Get(context.Background(), "o", "a")
	if err != nil || a.Active == nil || *a.Active || a.Dismissible != nil {
		t.Fatalf("announcement %v error %v", a, err)
	}
}

func TestWorkspaceUpdateOmitsMetrics(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.HandleFunc("PATCH /api/v1/organization/o/workspace/w", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data struct{ Attributes map[string]any }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		for _, key := range []string{"costCurrency", "driftAutoPaused", "effectiveExecutionMode", "driftLastChecked"} {
			if _, exists := body.Data.Attributes[key]; exists {
				t.Errorf("unexpected computed field %s", key)
			}
		}
		if body.Data.Attributes["driftDetectionEnabled"] != false {
			t.Error("explicit false missing")
		}
		testutil.WriteJSONAPI(t, w, http.StatusOK, &tk.Workspace{ID: "w"})
	})
	ws := &tk.Workspace{ID: "w", CostCurrency: new("USD"), DriftAutoPaused: new(false), EffectiveExecutionMode: new("remote"), DriftDetectionEnabled: new(false)}
	_, err := newTestClient(t, srv).Workspaces.Update(t.Context(), "o", ws)
	if err != nil || ws.CostCurrency == nil {
		t.Fatalf("update mutated input or failed: %v", err)
	}
}
