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
