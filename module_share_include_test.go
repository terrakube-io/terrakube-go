package terrakube_test

import (
	"io"
	"net/http"
	"testing"

	tk "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

func TestModuleVersionListExplicitShare(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("GET /api/v1/organization/o/module/m/version", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":[{"type":"module_version","id":"v","attributes":{"version":"1.0.0"},"relationships":{"module":{"data":{"type":"module","id":"m"}}}}],"included":[{"type":"module","id":"m","attributes":{"name":"network","refreshRevision":7},"relationships":{"share":{"data":[{"type":"module_share","id":"s"}]}}},{"type":"module_share","id":"s","attributes":{"consumerId":"consumer"},"relationships":{"module":{"data":{"type":"module","id":"m"}}}}]}`)
	})
	client := newTestClient(t, srv)
	for _, tc := range []struct {
		include string
		want    int
	}{{"module", 0}, {"module.share", 1}} {
		rows, err := client.ModuleVersions.List(t.Context(), "o", "m", &tk.ListOptions{Include: tc.include})
		if err != nil || len(rows) != 1 {
			t.Fatalf("list %s: %v", tc.include, err)
		}
		m := rows[0].Module
		if m == nil || m.ID != "m" || m.Name != "network" || m.RefreshRevision == nil || *m.RefreshRevision != 7 {
			t.Fatalf("missing module attributes with %q", tc.include)
		}
		if len(m.Shares) != tc.want || tc.want == 1 && m.Shares[0].ID != "s" {
			t.Errorf("%s returned %d shares, want %d", tc.include, len(m.Shares), tc.want)
		}
	}
}
