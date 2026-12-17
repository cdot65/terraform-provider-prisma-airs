package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const testEgressUUID = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"

func TestEgressAllowlistLifecycleAndDescriptionClear(t *testing.T) {
	ctx := context.Background()
	var mu sync.Mutex
	entries := map[string]map[string]any{}
	var lastPut map[string]any
	var lastQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		send := func(v any) {
			if err := json.NewEncoder(w).Encode(v); err != nil {
				t.Error(err)
			}
		}
		if r.URL.Path == "/token" {
			send(map[string]any{"access_token": "tok", "expires_in": 3600})
			return
		}
		if r.Header.Get("x-tsg-id") != "123" {
			t.Error("egress allowlist request missing x-tsg-id")
		}
		if r.URL.Query().Get("workspace_id") != "" {
			t.Error("egress allowlist must never inject workspace_id")
		}
		switch {
		case r.URL.Path == "/admin/egress-allowlist" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			rec := map[string]any{
				"id":              testEgressUUID,
				"organisation_id": "org-1",
				"domain":          b["domain"],
				"description":     b["description"],
				"status":          "active",
				"created_by":      "svc@example.com",
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T00:00:00Z",
				"object":          "egress-allowlist",
			}
			entries[testEgressUUID] = rec
			send(map[string]any{"id": testEgressUUID, "domain": b["domain"], "object": "egress-allowlist"})
		case r.URL.Path == "/admin/egress-allowlist" && r.Method == http.MethodGet:
			lastQuery = r.URL.RawQuery
			rows := make([]map[string]any, 0, len(entries))
			for _, e := range entries {
				rows = append(rows, e)
			}
			send(map[string]any{"object": "list", "total": len(rows), "data": rows})
		case r.URL.Path == "/admin/egress-allowlist/"+testEgressUUID:
			rec, ok := entries[testEgressUUID]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				send(map[string]any{"message": "not found"})
				return
			}
			switch r.Method {
			case http.MethodGet:
				send(rec)
			case http.MethodPut:
				var b map[string]any
				_ = json.NewDecoder(r.Body).Decode(&b)
				lastPut = b
				if d, exists := b["domain"]; exists {
					rec["domain"] = d
				}
				if d, exists := b["description"]; exists {
					rec["description"] = d
				}
				rec["last_updated_at"] = "2026-10-04T00:00:00Z"
				send(map[string]any{"success": true})
			case http.MethodDelete:
				delete(entries, testEgressUUID)
				send(map[string]any{"success": true})
			}
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	raw, err := Definition().Configure(product.Credentials{
		ClientID:      "cid",
		ClientSecret:  "sec",
		TsgID:         "123",
		TokenEndpoint: srv.URL + "/token",
	}, map[string]string{
		"data_endpoint":  srv.URL + "/data",
		"admin_endpoint": srv.URL + "/admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	c := raw.(*client)

	r := &egressAllowlistResource{client: c}
	var sr resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &sr)

	// Create with description.
	plan := tfsdk.State{Schema: sr.Schema}
	noErrors(t, plan.Set(ctx, egressAllowlistModel{
		ID:             types.StringUnknown(),
		OrganisationID: types.StringUnknown(),
		Domain:         types.StringValue("api.openai.com"),
		Description:    types.StringValue("OpenAI API"),
		Status:         types.StringUnknown(),
		CreatedBy:      types.StringUnknown(),
		CreatedAt:      types.StringUnknown(),
		LastUpdatedAt:  types.StringUnknown(),
	}))
	cr := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &cr)
	noErrors(t, cr.Diagnostics)

	var got egressAllowlistModel
	noErrors(t, cr.State.Get(ctx, &got))
	if got.ID.ValueString() != testEgressUUID || got.Domain.ValueString() != "api.openai.com" || got.Description.ValueString() != "OpenAI API" {
		t.Fatalf("unexpected created egress allowlist: %+v", got)
	}

	// Update domain and clear description via explicit null.
	updPlan := tfsdk.State{Schema: sr.Schema}
	noErrors(t, updPlan.Set(ctx, egressAllowlistModel{
		ID:             types.StringValue(testEgressUUID),
		OrganisationID: types.StringValue("org-1"),
		Domain:         types.StringValue("*.openai.com"),
		Description:    types.StringNull(),
		Status:         types.StringUnknown(),
		CreatedBy:      types.StringValue("svc@example.com"),
		CreatedAt:      types.StringValue("2026-10-03T00:00:00Z"),
		LastUpdatedAt:  types.StringUnknown(),
	}))
	ur := resource.UpdateResponse{State: cr.State}
	r.Update(ctx, resource.UpdateRequest{State: cr.State, Plan: tfsdk.Plan{Schema: sr.Schema, Raw: updPlan.Raw}}, &ur)
	noErrors(t, ur.Diagnostics)
	noErrors(t, ur.State.Get(ctx, &got))
	if got.Domain.ValueString() != "*.openai.com" || !got.Description.IsNull() {
		t.Fatalf("expected updated domain and cleared description, got %+v", got)
	}
	mu.Lock()
	if descVal, present := lastPut["description"]; !present || descVal != nil {
		t.Fatalf("expected PUT payload to clear description with null, got %+v", lastPut)
	}
	mu.Unlock()

	// Data source list with search + 1-based current_page -> 0-based API query.
	ds := &egressAllowlistsDataSource{client: c}
	var dsr datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &dsr)
	dcfg := tfsdk.State{Schema: dsr.Schema}
	noErrors(t, dcfg.Set(ctx, egressAllowlistsDataSourceModel{
		Search:      types.StringValue("openai"),
		PageSize:    types.Int64Value(25),
		CurrentPage: types.Int64Value(2),
		Items:       types.ListNull(types.ObjectType{AttrTypes: egressAllowlistItemAttrTypes()}),
		TotalCount:  types.Int64Null(),
	}))
	drr := datasource.ReadResponse{State: tfsdk.State{Schema: dsr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: dsr.Schema, Raw: dcfg.Raw}}, &drr)
	noErrors(t, drr.Diagnostics)
	mu.Lock()
	if !strings.Contains(lastQuery, "search=openai") || !strings.Contains(lastQuery, "page_size=25") || !strings.Contains(lastQuery, "current_page=1") {
		t.Fatalf("unexpected egress allowlist query params: %q", lastQuery)
	}
	mu.Unlock()

	// Import by UUID and reject non-UUID.
	imp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testEgressUUID}, &imp)
	noErrors(t, imp.Diagnostics)
	impBad := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "not-a-uuid"}, &impBad)
	if !impBad.Diagnostics.HasError() {
		t.Fatal("expected error when importing non-UUID egress allowlist ID")
	}

	// Delete confirms absence.
	del := resource.DeleteResponse{State: ur.State}
	r.Delete(ctx, resource.DeleteRequest{State: ur.State}, &del)
	noErrors(t, del.Diagnostics)
	if len(entries) != 0 {
		t.Fatal("expected egress allowlist entry deleted")
	}
}
