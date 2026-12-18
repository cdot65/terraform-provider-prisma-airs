package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type settingsHarness struct {
	mu          sync.Mutex
	fields      document
	status      string
	notFound    bool
	ignoreClear bool
	updateHits  int
	deleteHits  int
	lastUpdate  document
}

func defaultWorkspaceDoc(status string) document {
	return document{
		"id":              "ws-uuid-1",
		"name":            "parent-ws",
		"slug":            "ws-parent-123456",
		"scope_name":      "ws_parent",
		"description":     nil,
		"status":          status,
		"is_default":      0,
		"organisation_id": "123",
		"icon":            nil,
		"defaults":        nil,
		"rate_limits":     nil,
		"usage_limits":    nil,
		"created_at":      "2026-12-17T00:00:00Z",
		"last_updated_at": "2026-12-17T00:00:00Z",
	}
}

func newSettingsHarness(t *testing.T, h *settingsHarness) (*workspaceSettingsResource, resource.SchemaResponse) {
	t.Helper()
	if h.status == "" {
		h.status = "active"
	}
	if h.fields == nil {
		h.fields = defaultWorkspaceDoc(h.status)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			_, _ = w.Write([]byte(`{"access_token":"fixture-tok","expires_in":3600}`))
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/admin/workspaces/"):
			if h.notFound {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"workspace not found"}`))
				return
			}
			out := document{}
			for k, v := range h.fields {
				out[k] = v
			}
			out["status"] = h.status
			_ = json.NewEncoder(w).Encode(out)
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/admin/workspaces/"):
			if h.notFound {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"workspace not found"}`))
				return
			}
			h.updateHits++
			var body document
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			h.lastUpdate = body
			if !h.ignoreClear {
				for k, v := range body {
					h.fields[k] = v
				}
			}
			h.fields["last_updated_at"] = "2026-12-17T01:00:00Z"
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodDelete:
			h.deleteHits++
			w.WriteHeader(http.StatusMethodNotAllowed)
		default:
			t.Errorf("unexpected gateway route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	sdk, err := gw.NewClient(gw.Opts{
		ClientID:                "id",
		ClientSecret:            "secret",
		TsgID:                   "123",
		TokenEndpoint:           srv.URL + "/token",
		DataEndpoint:            srv.URL + "/data",
		AdminEndpoint:           srv.URL + "/admin",
		WithoutResponseDefaults: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	res := &workspaceSettingsResource{}
	var sr resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &sr)
	var cr resource.ConfigureResponse
	res.Configure(context.Background(), resource.ConfigureRequest{
		ProviderData: product.Data{"gateway": &client{sdk: sdk, organisation: "123"}},
	}, &cr)
	if cr.Diagnostics.HasError() {
		t.Fatal(cr.Diagnostics)
	}
	return res, sr
}

func settingsObj(t *testing.T, s resource.SchemaResponse, overrides map[string]attr.Value) types.Object {
	t.Helper()
	ctx := context.Background()
	ts := map[string]attr.Type{}
	vals := map[string]attr.Value{}
	for k, a := range s.Schema.Attributes {
		ts[k] = a.GetType()
		n, err := nullNative(ctx, ts[k])
		if err != nil {
			t.Fatal(err)
		}
		vals[k] = n
	}
	vals["workspace_id"] = types.StringValue("ws-uuid-1")
	for k, v := range overrides {
		vals[k] = v
	}
	return types.ObjectValueMust(ts, vals)
}

func defaultsValue(t *testing.T, s resource.SchemaResponse, configID types.String, meta map[string]string) types.Object {
	t.Helper()
	dt := s.Schema.Attributes["defaults"].GetType().(types.ObjectType)
	var metaVal attr.Value = types.DynamicNull()
	if meta != nil {
		mt := map[string]attr.Type{}
		mv := map[string]attr.Value{}
		for k, v := range meta {
			mt[k] = types.StringType
			mv[k] = types.StringValue(v)
		}
		metaVal = types.DynamicValue(types.ObjectValueMust(mt, mv))
	}
	return types.ObjectValueMust(dt.AttrTypes, map[string]attr.Value{
		"config_id": configID,
		"metadata":  metaVal,
	})
}

func rateLimitsValue(t *testing.T, s resource.SchemaResponse, rateType, unit string, value int64) types.List {
	t.Helper()
	lt := s.Schema.Attributes["rate_limits"].GetType().(types.ListType)
	et := lt.ElemType.(types.ObjectType)
	item := types.ObjectValueMust(et.AttrTypes, map[string]attr.Value{
		"type":  types.StringValue(rateType),
		"unit":  types.StringValue(unit),
		"value": types.Int64Value(value),
	})
	return types.ListValueMust(et, []attr.Value{item})
}

func usageLimitsValue(t *testing.T, s resource.SchemaResponse, kind string, credit float64, reset types.String, resetDays types.Int64, nextReset types.String) types.List {
	t.Helper()
	lt := s.Schema.Attributes["usage_limits"].GetType().(types.ListType)
	et := lt.ElemType.(types.ObjectType)
	item := types.ObjectValueMust(et.AttrTypes, map[string]attr.Value{
		"type":                types.StringValue(kind),
		"credit_limit":        types.Float64Value(credit),
		"alert_threshold":     types.Float64Null(),
		"periodic_reset":      reset,
		"periodic_reset_days": resetDays,
		"next_usage_reset_at": nextReset,
	})
	return types.ListValueMust(et, []attr.Value{item})
}

func TestGatewayWorkspaceSettingsCRUDAndClearOnDelete(t *testing.T) {
	ctx := context.Background()
	h := &settingsHarness{}
	res, sr := newSettingsHarness(t, h)

	// 1. Create with defaults.metadata only (no config_id, no icon, no limits).
	planObj := settingsObj(t, sr, map[string]attr.Value{
		"id":              types.StringUnknown(),
		"slug":            types.StringUnknown(),
		"status":          types.StringUnknown(),
		"last_updated_at": types.StringUnknown(),
		"defaults":        defaultsValue(t, sr, types.StringNull(), map[string]string{"team": "platform", "env": "prod"}),
	})
	planState := tfsdk.State{Schema: sr.Schema}
	if d := planState.Set(ctx, planObj); d.HasError() {
		t.Fatal(d)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: planState.Raw}}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics)
	}

	var st types.Object
	if d := createResp.State.Get(ctx, &st); d.HasError() {
		t.Fatal(d)
	}
	if st.Attributes()["id"].(types.String).ValueString() != "ws-uuid-1" {
		t.Fatalf("unexpected id: %v", st.Attributes()["id"])
	}
	if st.Attributes()["slug"].(types.String).ValueString() != "ws-parent-123456" {
		t.Fatalf("expected Gateway slug ws-parent-123456, got: %v", st.Attributes()["slug"])
	}

	// 2. Read detects remote drift on defaults.metadata.
	h.mu.Lock()
	h.fields["defaults"] = map[string]any{"config_id": nil, "metadata": map[string]any{"team": "drifted", "env": "prod"}}
	h.mu.Unlock()
	readResp := resource.ReadResponse{State: createResp.State}
	res.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics)
	}
	var drifted types.Object
	if d := readResp.State.Get(ctx, &drifted); d.HasError() {
		t.Fatal(d)
	}
	rawDefaults, err := nativeJSON(drifted.Attributes()["defaults"])
	if err != nil {
		t.Fatal(err)
	}
	if rawDefaults.(map[string]any)["metadata"].(map[string]any)["team"] != "drifted" {
		t.Fatalf("Read did not surface defaults.metadata drift: %#v", rawDefaults)
	}

	// 3. Update adds icon, config_id, rate_limits, usage_limits, and updated metadata.
	updPlanObj := settingsObj(t, sr, map[string]attr.Value{
		"id":              types.StringValue("ws-uuid-1"),
		"slug":            types.StringValue("ws-parent-123456"),
		"status":          types.StringUnknown(),
		"last_updated_at": types.StringUnknown(),
		"icon":            types.StringValue("rocket"),
		"defaults":        defaultsValue(t, sr, types.StringValue("cfg-uuid-1"), map[string]string{"team": "security"}),
		"rate_limits":     rateLimitsValue(t, sr, "requests", "rpm", 60),
		"usage_limits":    usageLimitsValue(t, sr, "tokens", 50000, types.StringNull(), types.Int64Null(), types.StringNull()),
	})
	updPlanState := tfsdk.State{Schema: sr.Schema}
	if d := updPlanState.Set(ctx, updPlanObj); d.HasError() {
		t.Fatal(d)
	}
	updResp := resource.UpdateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Update(ctx, resource.UpdateRequest{
		State: readResp.State,
		Plan:  tfsdk.Plan{Schema: sr.Schema, Raw: updPlanState.Raw},
	}, &updResp)
	if updResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updResp.Diagnostics)
	}

	// 4. Update clears icon, rate_limits, and usage_limits while retaining defaults.
	clearPartialObj := settingsObj(t, sr, map[string]attr.Value{
		"id":              types.StringValue("ws-uuid-1"),
		"slug":            types.StringValue("ws-parent-123456"),
		"status":          types.StringUnknown(),
		"last_updated_at": types.StringUnknown(),
		"defaults":        defaultsValue(t, sr, types.StringValue("cfg-uuid-1"), map[string]string{"team": "security"}),
	})
	clearPartialState := tfsdk.State{Schema: sr.Schema}
	if d := clearPartialState.Set(ctx, clearPartialObj); d.HasError() {
		t.Fatal(d)
	}
	clearPartialResp := resource.UpdateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Update(ctx, resource.UpdateRequest{
		State: updResp.State,
		Plan:  tfsdk.Plan{Schema: sr.Schema, Raw: clearPartialState.Raw},
	}, &clearPartialResp)
	if clearPartialResp.Diagnostics.HasError() {
		t.Fatalf("Partial clear Update failed: %v", clearPartialResp.Diagnostics)
	}
	if icon, _ := h.fields["icon"].(string); icon != "" {
		t.Fatalf("Partial clear did not clear icon: %#v", h.fields["icon"])
	}
	if rows, _ := h.fields["rate_limits"].([]any); len(rows) != 0 {
		t.Fatalf("Partial clear did not clear rate_limits: %#v", h.fields["rate_limits"])
	}
	if rows, _ := h.fields["usage_limits"].([]any); len(rows) != 0 {
		t.Fatalf("Partial clear did not clear usage_limits: %#v", h.fields["usage_limits"])
	}

	// 5. Delete clears remaining defaults and NEVER calls DELETE on the workspace.
	delResp := resource.DeleteResponse{State: clearPartialResp.State}
	res.Delete(ctx, resource.DeleteRequest{State: clearPartialResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", delResp.Diagnostics)
	}
	if h.deleteHits != 0 {
		t.Fatalf("Delete must never archive/delete the workspace, got %d DELETE calls", h.deleteHits)
	}
	if d, _ := h.fields["defaults"].(map[string]any); d["config_id"] != nil || len(d["metadata"].(map[string]any)) != 0 {
		t.Fatalf("Delete did not clear defaults: %#v", h.fields["defaults"])
	}
}

func TestGatewayWorkspaceSettingsNoOpCreateAndDeleteAvoidWrites(t *testing.T) {
	ctx := context.Background()
	h := &settingsHarness{}
	res, sr := newSettingsHarness(t, h)

	planObj := settingsObj(t, sr, map[string]attr.Value{
		"id":              types.StringUnknown(),
		"slug":            types.StringUnknown(),
		"status":          types.StringUnknown(),
		"last_updated_at": types.StringUnknown(),
	})
	planState := tfsdk.State{Schema: sr.Schema}
	if d := planState.Set(ctx, planObj); d.HasError() {
		t.Fatal(d)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: planState.Raw}}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("no-op Create failed: %v", createResp.Diagnostics)
	}
	if h.updateHits != 0 {
		t.Fatalf("expected 0 PUT calls when no settings are configured, got %d", h.updateHits)
	}

	delResp := resource.DeleteResponse{State: createResp.State}
	res.Delete(ctx, resource.DeleteRequest{State: createResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("no-op Delete failed: %v", delResp.Diagnostics)
	}
	if h.updateHits != 0 || h.deleteHits != 0 {
		t.Fatalf("expected 0 writes on no-op Delete, got put=%d delete=%d", h.updateHits, h.deleteHits)
	}
}

func TestGatewayWorkspaceSettingsValidateRejectsInvalidInputs(t *testing.T) {
	ctx := context.Background()
	res, sr := newSettingsHarness(t, &settingsHarness{})

	cases := map[string]types.Object{
		"embedded credential in metadata": settingsObj(t, sr, map[string]attr.Value{
			"defaults": defaultsValue(t, sr, types.StringNull(), map[string]string{"openai_api_key": "sk-secret"}),
		}),
		"non-object metadata": settingsObj(t, sr, map[string]attr.Value{
			"defaults": types.ObjectValueMust(
				sr.Schema.Attributes["defaults"].GetType().(types.ObjectType).AttrTypes,
				map[string]attr.Value{
					"config_id": types.StringNull(),
					"metadata":  types.DynamicValue(types.StringValue("not-an-object")),
				},
			),
		}),
		"whitespace workspace_id": settingsObj(t, sr, map[string]attr.Value{
			"workspace_id": types.StringValue("   "),
		}),
		"conflicting usage_limits reset": settingsObj(t, sr, map[string]attr.Value{
			"usage_limits": usageLimitsValue(t, sr, "tokens", 1000, types.StringValue("monthly"), types.Int64Value(30), types.StringNull()),
		}),
		"invalid next_usage_reset_at": settingsObj(t, sr, map[string]attr.Value{
			"usage_limits": usageLimitsValue(t, sr, "tokens", 1000, types.StringNull(), types.Int64Null(), types.StringValue("not-a-timestamp")),
		}),
	}

	for name, obj := range cases {
		t.Run(name, func(t *testing.T) {
			cfgState := tfsdk.State{Schema: sr.Schema}
			if d := cfgState.Set(ctx, obj); d.HasError() {
				t.Fatal(d)
			}
			var vr resource.ValidateConfigResponse
			res.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfgState.Raw}}, &vr)
			if !vr.Diagnostics.HasError() {
				t.Fatalf("expected ValidateConfig error for %s", name)
			}
		})
	}
}

func TestGatewayWorkspaceSettingsImportHydratesActiveSettings(t *testing.T) {
	ctx := context.Background()
	doc := defaultWorkspaceDoc("active")
	doc["name"] = "rocket parent-ws"
	doc["icon"] = "rocket"
	doc["defaults"] = map[string]any{"config_id": "cfg-1", "metadata": map[string]any{"team": "platform"}}
	doc["rate_limits"] = []any{map[string]any{"type": "requests", "unit": "rpm", "value": float64(60)}}
	doc["usage_limits"] = []any{map[string]any{"id": "ul-1", "type": "tokens", "status": "active", "credit_limit": float64(50000)}}
	doc["last_updated_at"] = "2026-12-17T01:00:00Z"

	res, sr := newSettingsHarness(t, &settingsHarness{fields: doc})

	impResp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.ImportState(ctx, resource.ImportStateRequest{ID: "ws-uuid-1"}, &impResp)
	if impResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", impResp.Diagnostics)
	}
	var st types.Object
	if d := impResp.State.Get(ctx, &st); d.HasError() {
		t.Fatal(d)
	}
	if st.Attributes()["icon"].(types.String).ValueString() != "rocket" {
		t.Fatalf("imported icon missing: %v", st.Attributes()["icon"])
	}
	if st.Attributes()["defaults"].IsNull() {
		t.Fatal("imported defaults must not be null when remote defaults are populated")
	}
	if st.Attributes()["rate_limits"].IsNull() || len(st.Attributes()["rate_limits"].(types.List).Elements()) != 1 {
		t.Fatalf("imported rate_limits missing: %v", st.Attributes()["rate_limits"])
	}
	if st.Attributes()["usage_limits"].IsNull() || len(st.Attributes()["usage_limits"].(types.List).Elements()) != 1 {
		t.Fatalf("imported usage_limits missing: %v", st.Attributes()["usage_limits"])
	}
}

func TestGatewayWorkspaceSettingsImportLeavesEmptySettingsNullAndRejectsBadState(t *testing.T) {
	ctx := context.Background()

	// Empty remote defaults/lists remain null.
	emptyDoc := defaultWorkspaceDoc("active")
	emptyDoc["icon"] = ""
	emptyDoc["defaults"] = map[string]any{"config_id": nil, "metadata": map[string]any{}}
	emptyDoc["rate_limits"] = []any{}
	emptyDoc["usage_limits"] = []any{}
	res, sr := newSettingsHarness(t, &settingsHarness{fields: emptyDoc})
	impResp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.ImportState(ctx, resource.ImportStateRequest{ID: "ws-uuid-1"}, &impResp)
	if impResp.Diagnostics.HasError() {
		t.Fatalf("ImportState of empty settings failed: %v", impResp.Diagnostics)
	}
	var st types.Object
	if d := impResp.State.Get(ctx, &st); d.HasError() {
		t.Fatal(d)
	}
	for _, key := range []string{"icon", "defaults", "rate_limits", "usage_limits"} {
		if !st.Attributes()[key].IsNull() {
			t.Fatalf("expected empty remote %s to import as null, got %v", key, st.Attributes()[key])
		}
	}

	// Slashed ID rejected.
	badIDResp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.ImportState(ctx, resource.ImportStateRequest{ID: "ws-uuid-1/scope"}, &badIDResp)
	if !badIDResp.Diagnostics.HasError() {
		t.Fatal("expected slashed import ID to be rejected")
	}

	// Remote embedded credential rejected.
	credDoc := defaultWorkspaceDoc("active")
	credDoc["defaults"] = map[string]any{"config_id": nil, "metadata": map[string]any{"api_key": "sk-secret"}}
	credRes, credSR := newSettingsHarness(t, &settingsHarness{fields: credDoc})
	credResp := resource.ImportStateResponse{State: tfsdk.State{Schema: credSR.Schema}}
	credRes.ImportState(ctx, resource.ImportStateRequest{ID: "ws-uuid-1"}, &credResp)
	if !credResp.Diagnostics.HasError() {
		t.Fatal("expected remote embedded credential in defaults.metadata to be rejected on import")
	}

	// Archived workspace rejected.
	archRes, archSR := newSettingsHarness(t, &settingsHarness{status: "archived"})
	archResp := resource.ImportStateResponse{State: tfsdk.State{Schema: archSR.Schema}}
	archRes.ImportState(ctx, resource.ImportStateRequest{ID: "ws-uuid-1"}, &archResp)
	if !archResp.Diagnostics.HasError() {
		t.Fatal("expected archived workspace to be rejected on import")
	}
}

func TestGatewayWorkspaceSettingsMissingArchivedAndIgnoredClear(t *testing.T) {
	ctx := context.Background()

	// Create on archived workspace fails.
	archRes, sr := newSettingsHarness(t, &settingsHarness{status: "archived"})
	planObj := settingsObj(t, sr, map[string]attr.Value{
		"id":              types.StringUnknown(),
		"slug":            types.StringUnknown(),
		"status":          types.StringUnknown(),
		"last_updated_at": types.StringUnknown(),
		"icon":            types.StringValue("rocket"),
	})
	ps := tfsdk.State{Schema: sr.Schema}
	if d := ps.Set(ctx, planObj); d.HasError() {
		t.Fatal(d)
	}
	cr := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	archRes.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: ps.Raw}}, &cr)
	if !cr.Diagnostics.HasError() {
		t.Fatal("expected Create on archived workspace to fail")
	}

	// Read on 404 removes resource from state without error.
	h404 := &settingsHarness{notFound: true}
	res404, sr404 := newSettingsHarness(t, h404)
	existing := settingsObj(t, sr404, map[string]attr.Value{
		"id":     types.StringValue("ws-uuid-1"),
		"slug":   types.StringValue("ws-parent-123456"),
		"status": types.StringValue("active"),
		"icon":   types.StringValue("rocket"),
	})
	st404 := tfsdk.State{Schema: sr404.Schema}
	if d := st404.Set(ctx, existing); d.HasError() {
		t.Fatal(d)
	}
	rr := resource.ReadResponse{State: st404}
	res404.Read(ctx, resource.ReadRequest{State: st404}, &rr)
	if rr.Diagnostics.HasError() {
		t.Fatalf("Read on 404 should remove state cleanly, got: %v", rr.Diagnostics)
	}
	if !rr.State.Raw.IsNull() {
		t.Fatal("Read on 404 must remove resource from state")
	}

	// Delete on 404 removes resource cleanly.
	dr404 := resource.DeleteResponse{State: st404}
	res404.Delete(ctx, resource.DeleteRequest{State: st404}, &dr404)
	if dr404.Diagnostics.HasError() {
		t.Fatalf("Delete on 404 should succeed cleanly, got: %v", dr404.Diagnostics)
	}

	// Delete fails if remote ignores clearing a managed setting.
	ignDoc := defaultWorkspaceDoc("active")
	ignDoc["defaults"] = map[string]any{"config_id": nil, "metadata": map[string]any{"team": "stuck"}}
	ignRes, ignSR := newSettingsHarness(t, &settingsHarness{fields: ignDoc, ignoreClear: true})
	ignObj := settingsObj(t, ignSR, map[string]attr.Value{
		"id":       types.StringValue("ws-uuid-1"),
		"slug":     types.StringValue("ws-parent-123456"),
		"status":   types.StringValue("active"),
		"defaults": defaultsValue(t, ignSR, types.StringNull(), map[string]string{"team": "stuck"}),
	})
	ignState := tfsdk.State{Schema: ignSR.Schema}
	if d := ignState.Set(ctx, ignObj); d.HasError() {
		t.Fatal(d)
	}
	ignDel := resource.DeleteResponse{State: ignState}
	ignRes.Delete(ctx, resource.DeleteRequest{State: ignState}, &ignDel)
	if !ignDel.Diagnostics.HasError() {
		t.Fatal("expected Delete to fail when server ignores clearing managed defaults")
	}
}
