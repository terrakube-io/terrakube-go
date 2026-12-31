package terrakube_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	tk "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func TestRegistryMetadataReads(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/o/module", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":[
			{"type":"module","id":"old","attributes":{"name":"legacy"}},
			{"type":"module","id":"new","attributes":{"refreshRevision":0}},
			{"type":"module","id":"m","attributes":{"refreshRevision":7}}
		]}`)
	})
	digest := strings.Repeat("c", 64)
	srv.HandleFunc("GET /api/v1/organization/o/module/m/version", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data":[
			{"type":"module_version","id":"tag","attributes":{"version":"1.0.0","previewBranch":null,"previewSha256":null}},
			{"type":"module_version","id":"v","attributes":{"version":"1.1.0-branch.1","previewBranch":"feature/example","previewSha256":"%s"}}
		]}`, digest)
	})
	client := newTestClient(t, srv)
	modules, err := client.Modules.List(t.Context(), "o", nil)
	if err != nil || len(modules) != 3 {
		t.Fatalf("list modules: %v, got %d", err, len(modules))
	}
	if modules[0].RefreshRevision != nil || modules[1].RefreshRevision == nil || *modules[1].RefreshRevision != 0 ||
		modules[2].RefreshRevision == nil || *modules[2].RefreshRevision != 7 {
		t.Error("expected omitted, zero and positive refresh revisions to remain distinct")
	}
	versions, err := client.ModuleVersions.List(t.Context(), "o", "m", nil)
	if err != nil || len(versions) != 2 {
		t.Fatalf("list versions: %v, got %d", err, len(versions))
	}
	tag, preview := versions[0], versions[1]
	if tag.PreviewBranch != nil || tag.PreviewSHA256 != nil || preview.PreviewBranch == nil ||
		*preview.PreviewBranch != "feature/example" || preview.PreviewSHA256 == nil || *preview.PreviewSHA256 != digest {
		t.Error("expected preview metadata only on the branch version")
	}
}

func TestRegistryMetadataOmittedFromTypedWrites(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	type node struct {
		Type       string
		Attributes map[string]any
	}
	srv.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data     node
			Included []node
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if len(body.Included) != 1 {
			t.Errorf("expected one related record on %s %s", r.Method, r.URL.Path)
		}
		for _, item := range append(body.Included, body.Data) {
			for _, key := range []string{
				"nextRefresh", "lastRefresh", "lastTagDetectedAt", "lastRefreshError",
				"refreshRevision", "previewBranch", "previewSha256",
			} {
				if _, ok := item.Attributes[key]; ok {
					t.Errorf("%s %s sent %s on %s", r.Method, r.URL.Path, key, item.Type)
				}
			}
			if item.Type == "module" && item.Attributes["name"] != "network" ||
				item.Type == "module_version" && item.Attributes["version"] != "1.1.0-branch.1" {
				t.Errorf("dropped writable attributes from %s", item.Type)
			}
		}
		_, _ = fmt.Fprintf(w, `{"data":{"type":"%s","id":"saved"}}`, body.Data.Type)
	})
	client := newTestClient(t, srv)
	stamp := time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC)
	mod := &tk.Module{
		ID:                "m",
		Name:              "network",
		NextRefresh:       new(stamp.Add(time.Hour)),
		LastRefresh:       new(stamp),
		LastTagDetectedAt: new(stamp.Add(-time.Hour)),
		LastRefreshError:  new("could not list tags"),
		RefreshRevision:   new(int64(0)),
	}
	version := &tk.ModuleVersion{ID: "v", Version: "1.1.0-branch.1", PreviewBranch: new("feature/example"), PreviewSHA256: new(strings.Repeat("c", 64))}
	withVersion, withModule := *mod, *version
	withVersion.Versions = []*tk.ModuleVersion{version}
	withModule.Module = mod
	if _, err := client.Modules.Create(t.Context(), "o", &withVersion); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Modules.Update(t.Context(), "o", &withVersion); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ModuleVersions.Create(t.Context(), "o", "m", &withModule); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ModuleVersions.Update(t.Context(), "o", "m", &withModule); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Organizations.Update(t.Context(), &tk.Organization{ID: "o", Modules: []*tk.Module{mod}}); err != nil {
		t.Fatal(err)
	}
	if mod.NextRefresh == nil || mod.LastRefresh == nil || mod.LastTagDetectedAt == nil || mod.LastRefreshError == nil ||
		mod.RefreshRevision == nil || withVersion.RefreshRevision == nil || version.PreviewBranch == nil ||
		version.PreviewSHA256 == nil || withModule.PreviewBranch == nil || withModule.PreviewSHA256 == nil {
		t.Error("write mutated the caller's registry metadata")
	}
}
