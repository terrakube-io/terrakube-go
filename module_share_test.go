package terrakube_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"testing"

	tk "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func TestModuleSharesReadOnly(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	const path = "/api/v1/organization/o/module/m/share"
	const row = `{"type":"module_share","id":"s","attributes":{"consumerId":"consumer"},"relationships":{"module":{"data":{"type":"module","id":"m"}}}}`
	srv.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		if filter := r.URL.Query().Get("filter[module_share]"); filter != "id==s" {
			t.Errorf("filter = %q", filter)
		}
		_, _ = fmt.Fprintf(w, `{"data":[%s]}`, row)
	})
	srv.HandleFunc("GET "+path+"/s", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data":%s}`, row)
	})
	shares := newTestClient(t, srv).ModuleShares
	service := reflect.TypeOf(shares)
	if service.NumMethod() != 2 || service.Method(0).Name != "Get" || service.Method(1).Name != "List" {
		t.Fatal("module shares should only offer Get and List")
	}
	list, err := shares.List(t.Context(), "o", "m", &tk.ListOptions{Filter: "id==s"})
	if err != nil || len(list) != 1 || list[0].ID != "s" {
		t.Fatalf("list shares: %v %v", list, err)
	}
	grant, err := shares.Get(t.Context(), "o", "m", "s")
	if err != nil || grant.ConsumerID != "consumer" || grant.Module == nil || grant.Module.ID != "m" {
		t.Fatalf("get share: %v %v", grant, err)
	}
	for field, ids := range map[string][3]string{"organizationID": {"", "m", "s"}, "moduleID": {"o", "", "s"}, "shareID": {"o", "m", ""}} {
		_, err := shares.Get(t.Context(), ids[0], ids[1], ids[2])
		assertValidationError(t, err, field)
	}
}

func TestModuleWritesDropShareLinks(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/o/module/m", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"type":"module","id":"m","attributes":{"name":"network"},"relationships":{"share":{"data":[{"type":"module_share","id":"s"}]},"vcs":{"data":{"type":"vcs","id":"v"}}}}}`)
	})
	srv.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		type node struct {
			Type          string
			Relationships map[string]json.RawMessage
		}
		var document struct {
			Data     node
			Included []node
		}
		if err := json.NewDecoder(r.Body).Decode(&document); err != nil {
			t.Error(err)
			return
		}
		for _, n := range append(document.Included, document.Data) {
			if n.Type == "module_share" || n.Relationships["share"] != nil {
				t.Error("write included a grant or grant relationship")
			}
			if n.Type == "module" && n.Relationships["vcs"] == nil {
				t.Error("lost the VCS relationship")
			}
		}
		_, _ = fmt.Fprintf(w, `{"data":{"type":"%s","id":"saved"}}`, document.Data.Type)
	})
	client := newTestClient(t, srv)
	mod, err := client.Modules.Get(t.Context(), "o", "m")
	if err != nil || len(mod.Shares) != 1 || mod.Shares[0].ID != "s" {
		t.Fatalf("module share link: %v %v", mod, err)
	}
	if _, err := client.Modules.Update(t.Context(), "o", mod); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Organizations.Update(t.Context(), &tk.Organization{ID: "o", Modules: []*tk.Module{mod}}); err != nil {
		t.Fatal(err)
	}
	if len(mod.Shares) != 1 || mod.Shares[0].ID != "s" {
		t.Fatal("write mutated input")
	}
}
