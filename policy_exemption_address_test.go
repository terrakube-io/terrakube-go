package terrakube_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	terrakube "github.com/terrakube-io/terrakube-go"
	"github.com/terrakube-io/terrakube-go/testutil"
)

const exemptionAddress = "module.edge[\"eu-west\"].aws_instance.web[1]"

func TestPolicyExemptionAddress(t *testing.T) {
	t.Parallel()
	for _, test := range []string{
		"create", "sparse create", "update", "sparse update", "null expiry", "zero fraction", "offset",
		"ignore", "ignore update", "denied", "unsupported", "unreadable",
		"lost address", "lost expiry", "failed activation", "bad expiry",
	} {
		t.Run(test, func(t *testing.T) {
			t.Parallel()
			srv := testutil.NewServer(t)
			previous := time.Date(2032, 7, 4, 12, 0, 0, 0, time.UTC)
			expired := time.Unix(0, 0).UTC()
			var mu sync.Mutex
			stored := &terrakube.PolicyExemption{ID: "e", ExpiresAt: &previous}
			var writes []string
			var reads int
			const collection = "/api/v1/organization/o/policyExemption"
			srv.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if r.Header.Get("Authorization") != "Bearer test-token" {
					t.Error("missing authorization")
				}
				if r.Method == http.MethodGet {
					reads++
					if r.URL.Query().Has("fields[policy_exemption]") {
						if test == "denied" {
							w.WriteHeader(http.StatusForbidden)
							return
						}
						if test == "unsupported" {
							w.WriteHeader(http.StatusBadRequest)
							return
						}
						if r.URL.Path == collection {
							if !r.URL.Query().Has("filter[policy_exemption]") {
								t.Error("unbounded capability check")
							}
							testutil.WriteJSONAPIList(t, w, http.StatusOK, []*terrakube.PolicyExemption{})
							return
						}
					} else if test == "unreadable" {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					testutil.WriteJSONAPI(t, w, http.StatusOK, stored)
					return
				}
				writes = append(writes, r.Method)
				if r.Method == http.MethodDelete {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				var doc struct {
					Data struct{ Attributes map[string]any }
				}
				if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
					t.Error(err)
					w.WriteHeader(400)
					return
				}
				a := doc.Data.Attributes
				switch len(writes) {
				case 1:
					if a["expiresAt"] != expired.Format(time.RFC3339) || a["resourceAddress"] != exemptionAddress {
						t.Errorf("first write must be expired and scoped: %+v", a)
					}
					stored.ExpiresAt = &expired
					echo := *stored
					echo.ResourceAddress = new(exemptionAddress)
					if test != "ignore" && test != "ignore update" {
						stored.ResourceAddress = echo.ResourceAddress
					}
					if r.Method == http.MethodPost {
						testutil.WriteJSONAPI(t, w, http.StatusCreated, &echo)
						return
					}
				case 2:
					if stored.ResourceAddress == nil || *stored.ResourceAddress != exemptionAddress {
						t.Error("activated before checking the address")
					}
					if a["resourceAddress"] != exemptionAddress {
						t.Error("missing address on activation")
					}
					if test == "failed activation" {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					var want any = previous.Format(time.RFC3339)
					stored.ExpiresAt = &previous
					if test == "sparse create" || test == "null expiry" {
						want = nil
						stored.ExpiresAt = nil
					}
					if test == "offset" {
						want = "2032-07-04T14:00:00+02:00"
					}
					if v, ok := a["expiresAt"]; !ok || v != want {
						t.Errorf("activation = %v, want expiry %v", a, want)
					}
					if test == "lost address" {
						stored.ResourceAddress = nil
					}
					if test == "lost expiry" {
						stored.ExpiresAt = nil
					}
				default:
					if a["expiresAt"] != expired.Format(time.RFC3339) {
						t.Errorf("expected compensation, got %+v", a)
					}
					stored.ExpiresAt = &expired
				}
				w.WriteHeader(http.StatusNoContent)
			})
			service := newTestClient(t, srv).PolicyExemptions
			in := &terrakube.PolicyExemption{ResourceAddress: new(exemptionAddress), ExpiresAt: &previous}
			patch := terrakube.Patch{Attributes: map[string]any{"resourceAddress": exemptionAddress}}
			var result *terrakube.PolicyExemption
			var err error
			switch test {
			case "create":
				result, err = service.Create(t.Context(), "o", in)
			case "update":
				in.ID = "e"
				result, err = service.Update(t.Context(), "o", in)
			case "sparse update", "ignore update", "lost address", "lost expiry", "failed activation":
				result, err = service.UpdateFieldsByID(t.Context(), "e", patch)
			case "zero fraction", "offset":
				value := "2032-07-04T12:00:00.000Z"
				if test == "offset" {
					value = "2032-07-04T14:00:00.000+02:00"
				}
				result, err = service.UpdateFieldsByID(t.Context(), "e", terrakube.Patch{Attributes: map[string]any{
					"resourceAddress": exemptionAddress, "expiresAt": value,
				}})
			case "bad expiry":
				result, err = service.UpdateFieldsByID(t.Context(), "e", terrakube.Patch{Attributes: map[string]any{
					"resourceAddress": exemptionAddress, "expiresAt": "yesterday",
				}})
			case "null expiry":
				patch.Attributes["expiresAt"] = nil
				result, err = service.UpdateFields(t.Context(), "o", "e", patch)
			default:
				result, err = service.CreateFields(t.Context(), "o", patch)
			}
			mu.Lock()
			defer mu.Unlock()
			if !in.ExpiresAt.Equal(previous) || patch.Attributes["expiresAt"] != nil {
				t.Fatal("mutated caller's expiry")
			}
			switch test {
			case "unsupported", "denied", "bad expiry":
				if err == nil || len(writes) != 0 {
					t.Fatalf("preflight: %v, writes %v", err, writes)
				}
			case "ignore", "unreadable":
				if err == nil || !reflect.DeepEqual(writes, []string{"POST", "DELETE"}) {
					t.Fatalf("verification: %v, writes %v", err, writes)
				}
			case "ignore update", "failed activation", "lost address", "lost expiry":
				expected := map[string]int{"ignore update": 1, "failed activation": 2, "lost address": 3, "lost expiry": 3}[test]
				if err == nil || len(writes) != expected || stored.ExpiresAt == nil || !stored.ExpiresAt.Equal(expired) {
					t.Fatalf("existing exemption must remain expired: %v, writes %v", err, writes)
				}
				for _, method := range writes {
					if method != http.MethodPatch {
						t.Fatalf("expected only PATCHes, got %v", writes)
					}
				}
			default:
				if err != nil || result.ResourceAddress == nil || *result.ResourceAddress != exemptionAddress || len(writes) != 2 || reads != 3 {
					t.Fatalf("round trip: %+v %v, writes %v, reads %d", result, err, writes, reads)
				}
			}
		})
	}
}

func TestPolicyExemptionAddressOmittedAndCleared(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("POST /api/v1/organization/o/policyExemption", func(w http.ResponseWriter, r *http.Request) {
		data, _ := decodeDocument(t, r)["data"].(map[string]any)
		attrs, _ := data["attributes"].(map[string]any)
		if _, present := attrs["resourceAddress"]; present {
			t.Error("legacy request included resourceAddress")
		}
		testutil.WriteJSONAPI(t, w, http.StatusCreated, newTestPolicyExemption())
	})
	srv.HandleFunc("PATCH /api/v1/policy_exemption/e", func(w http.ResponseWriter, r *http.Request) {
		data, _ := decodeDocument(t, r)["data"].(map[string]any)
		if !reflect.DeepEqual(data["attributes"], map[string]any{"resourceAddress": nil}) {
			t.Errorf("clear: %v", data)
		}
		testutil.WriteJSONAPI(t, w, http.StatusOK, &terrakube.PolicyExemption{ID: "e"})
	})
	service := newTestClient(t, srv).PolicyExemptions
	if _, err := service.Create(t.Context(), "o", newTestPolicyExemption()); err != nil {
		t.Fatal(err)
	}
	got, err := service.UpdateFieldsByID(t.Context(), "e", terrakube.Patch{Attributes: map[string]any{"resourceAddress": nil}})
	if err != nil || got.ResourceAddress != nil {
		t.Fatalf("explicit null: %+v %v", got, err)
	}
	for _, address := range []string{"", "  ", " padded", "a\nb", strings.Repeat("a", 513), strings.Repeat("😀", 257)} {
		_, err = service.Create(t.Context(), "o", &terrakube.PolicyExemption{ResourceAddress: &address})
		var invalid *terrakube.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != "resourceAddress" {
			t.Errorf("got %v, want address validation error", err)
		}
	}
}

func TestPolicyExemptionAddressRejectsFractionalExpiry(t *testing.T) {
	t.Parallel()
	srv := testutil.NewServer(t)
	srv.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected %s before expiry validation", r.Method)
		w.WriteHeader(http.StatusBadRequest)
	})
	service := newTestClient(t, srv).PolicyExemptions
	ctx := t.Context()
	expiry := time.Date(2032, 7, 4, 12, 0, 0, 123000000, time.UTC)
	entity := &terrakube.PolicyExemption{ResourceAddress: new(exemptionAddress), ExpiresAt: &expiry}
	patch := terrakube.Patch{Attributes: map[string]any{
		"resourceAddress": exemptionAddress, "expiresAt": "2032-07-04T14:00:00.000000001+02:00",
	}}
	check := func(_ *terrakube.PolicyExemption, err error) {
		t.Helper()
		var invalid *terrakube.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != "expiresAt" {
			t.Errorf("expected expiry validation error, got %v", err)
		}
	}
	check(service.Create(ctx, "o", entity))
	entity.ID = "e"
	check(service.Update(ctx, "o", entity))
	check(service.CreateFields(ctx, "o", patch))
	check(service.UpdateFields(ctx, "o", "e", patch))
	check(service.UpdateFieldsByID(ctx, "e", patch))
	patch.Attributes["expiresAt"] = "2032-07-04T12:00:00.0000000001Z"
	check(service.UpdateFieldsByID(ctx, "e", patch))
}
