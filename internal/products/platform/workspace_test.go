package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cdot65/prisma-airs-go/aisec/iam"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const testWorkspaceUUID = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"

type workspaceHarness struct {
	mu               sync.Mutex
	scope            bool
	scopeDescription string
	resources        []iam.IAMScopeResource
	workspaces       map[string]map[string]any
	iamWrites        int
	wsWrites         int
	wsDeletes        int
	failBinding      bool
	ambiguousScope   bool
	ambiguousCreate  bool
	rejectCreate     bool
	rejectScope      bool
	lastUpdateBody   map[string]any
}

func newWorkspaceHarness(t *testing.T, existingScope bool) (*workspaceResource, resource.SchemaResponse, *workspaceHarness) {
	t.Helper()
	h := &workspaceHarness{
		scope:      existingScope,
		workspaces: map[string]map[string]any{},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		reply := func(v any) {
			if err := json.NewEncoder(w).Encode(v); err != nil {
				t.Error(err)
			}
		}
		if r.URL.Path == "/token" {
			reply(map[string]any{"access_token": "tok", "token_type": "Bearer", "expires_in": 3600})
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing bearer token on %s %s", r.Method, r.URL.Path)
		}
		switch {
		case r.URL.Path == "/iam/scopes" && r.Method == http.MethodPost:
			if r.Header.Get("x-tsg-id") != "123" {
				t.Error("IAM request missing x-tsg-id")
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if h.rejectScope {
				w.WriteHeader(http.StatusBadRequest)
				reply(map[string]any{"message": "invalid scope"})
				return
			}
			h.iamWrites++
			h.scope = true
			h.scopeDescription, _ = body["description"].(string)
			h.resources = []iam.IAMScopeResource{}
			if h.ambiguousScope {
				w.WriteHeader(http.StatusInternalServerError)
				reply(map[string]any{"message": "ambiguous"})
				return
			}
			reply(map[string]any{"name": body["name"], "description": h.scopeDescription, "resources": h.resources, "tsg_id": "123", "id": body["name"].(string) + ":123"})
		case strings.HasPrefix(r.URL.Path, "/iam/scopes/"):
			if r.Header.Get("x-tsg-id") != "123" {
				t.Error("IAM request missing x-tsg-id")
			}
			name := strings.TrimPrefix(r.URL.Path, "/iam/scopes/")
			if !h.scope {
				w.WriteHeader(http.StatusNotFound)
				reply(map[string]any{"message": "not found"})
				return
			}
			switch r.Method {
			case http.MethodGet:
				res := h.resources
				if res == nil {
					res = []iam.IAMScopeResource{}
				}
				reply(map[string]any{"name": name, "description": h.scopeDescription, "resources": res, "tsg_id": "123", "id": name + ":123"})
			case http.MethodPut:
				if h.failBinding {
					w.WriteHeader(http.StatusInternalServerError)
					reply(map[string]any{"message": "binding failed"})
					return
				}
				var body struct {
					Name        string                 `json:"name"`
					Description string                 `json:"description"`
					Resources   []iam.IAMScopeResource `json:"resources"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				h.iamWrites++
				h.scopeDescription = body.Description
				h.resources = body.Resources
				if h.resources == nil {
					h.resources = []iam.IAMScopeResource{}
				}
				reply(map[string]any{"name": name, "description": h.scopeDescription, "resources": h.resources, "tsg_id": "123", "id": name + ":123"})
			case http.MethodDelete:
				h.iamWrites++
				h.scope = false
				h.resources = nil
				w.WriteHeader(http.StatusNoContent)
			}
		case r.URL.Path == "/ws/workspaces" && r.Method == http.MethodPost:
			if r.Header.Get("x-tsg-id") != "" {
				t.Error("Workspace Service request must omit x-tsg-id")
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if h.rejectCreate {
				w.WriteHeader(http.StatusBadRequest)
				reply(map[string]any{"message": "bad workspace request"})
				return
			}
			h.wsWrites++
			rec := map[string]any{
				"id":          testWorkspaceUUID,
				"name":        body["name"],
				"description": body["description"],
				"scope_name":  body["scope_name"],
				"is_default":  false,
				"status":      "active",
				"tsg_id":      "123",
				"created_at":  "2026-10-03T00:00:00Z",
				"updated_at":  "2026-10-03T00:00:00Z",
				"created_by":  "svc@example.com",
			}
			h.workspaces[testWorkspaceUUID] = rec
			if h.ambiguousCreate {
				w.WriteHeader(http.StatusInternalServerError)
				reply(map[string]any{"message": "timeout"})
				return
			}
			reply(rec)
		case r.URL.Path == "/ws/workspaces" && r.Method == http.MethodGet:
			if r.Header.Get("x-tsg-id") != "" {
				t.Error("Workspace Service request must omit x-tsg-id")
			}
			exactName := r.URL.Query().Get("exact_name")
			nameFilter := r.URL.Query().Get("name")
			var items []map[string]any
			for _, rec := range h.workspaces {
				n, _ := rec["name"].(string)
				if exactName != "" && n != exactName {
					continue
				}
				if nameFilter != "" && !strings.Contains(strings.ToLower(n), strings.ToLower(nameFilter)) {
					continue
				}
				items = append(items, rec)
			}
			if items == nil {
				items = []map[string]any{}
			}
			reply(map[string]any{"workspaces": items, "total_count": len(items), "limit": 20, "offset": 0})
		case strings.HasPrefix(r.URL.Path, "/ws/workspaces/"):
			if r.Header.Get("x-tsg-id") != "" {
				t.Error("Workspace Service request must omit x-tsg-id")
			}
			id := strings.TrimPrefix(r.URL.Path, "/ws/workspaces/")
			if r.Method == http.MethodDelete {
				h.wsDeletes++
				w.WriteHeader(http.StatusMethodNotAllowed)
				reply(map[string]any{"message": "method not allowed"})
				return
			}
			rec, ok := h.workspaces[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				reply(map[string]any{"message": "not found"})
				return
			}
			if r.Method == http.MethodPut {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				h.wsWrites++
				h.lastUpdateBody = body
				rec["name"] = body["name"]
				rec["description"] = body["description"]
				rec["updated_at"] = "2026-10-04T00:00:00Z"
				reply(rec)
				return
			}
			reply(rec)
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	rawClient, err := Definition().Configure(product.Credentials{
		ClientID:                 "cid",
		ClientSecret:             "sec",
		TsgID:                    "123",
		TokenEndpoint:            srv.URL + "/token",
		WorkspaceServiceEndpoint: srv.URL + "/ws",
		IAMEndpoint:              srv.URL + "/iam",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	res := &workspaceResource{client: rawClient.(*Client)}
	var sr resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &sr)
	return res, sr, h
}

func assertNoErrors(t *testing.T, d diag.Diagnostics) {
	t.Helper()
	if d.HasError() {
		t.Fatalf("unexpected diagnostics: %v", d)
	}
}

func workspacePlanState(t *testing.T, sr resource.SchemaResponse, mode string, name string, desc types.String) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	model := workspaceModel{
		Name:                types.StringValue(name),
		ScopeName:           types.StringValue("tf_apps"),
		ScopeManagement:     types.StringValue(mode),
		Description:         desc,
		ID:                  types.StringUnknown(),
		IsDefault:           types.BoolUnknown(),
		Status:              types.StringUnknown(),
		TSGID:               types.StringUnknown(),
		CreatedAt:           types.StringUnknown(),
		UpdatedAt:           types.StringUnknown(),
		CreatedBy:           types.StringUnknown(),
		ScopeOwnershipToken: types.StringUnknown(),
		ScopeOwned:          types.BoolUnknown(),
		ScopeBindingReady:   types.BoolUnknown(),
		ProvisioningStage:   types.StringUnknown(),
	}
	st := tfsdk.State{Schema: sr.Schema}
	assertNoErrors(t, st.Set(ctx, model))
	return st
}

func TestWorkspaceManagedLifecycleAndDescriptionClear(t *testing.T) {
	ctx := context.Background()
	r, sr, h := newWorkspaceHarness(t, false)

	// Create with description.
	plan := workspacePlanState(t, sr, "managed", "Prod Apps", types.StringValue("Initial desc"))
	created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
	assertNoErrors(t, created.Diagnostics)

	var got workspaceModel
	assertNoErrors(t, created.State.Get(ctx, &got))
	if got.ID.ValueString() != testWorkspaceUUID || !got.ScopeOwned.ValueBool() || !got.ScopeBindingReady.ValueBool() || got.ProvisioningStage.ValueString() != "ready" {
		t.Fatalf("unexpected created state: %+v", got)
	}
	if got.Description.ValueString() != "Initial desc" || got.TSGID.ValueString() != "123" || got.CreatedBy.ValueString() != "svc@example.com" {
		t.Fatalf("unexpected workspace metadata: %+v", got)
	}
	h.mu.Lock()
	if len(h.resources) != 1 || h.resources[0].ResourceType != string(iam.ResourceTypeAIRSWorkspace) || h.resources[0].ResourceID != testWorkspaceUUID {
		t.Fatalf("expected canonical airs_workspace binding, got %+v", h.resources)
	}
	h.mu.Unlock()

	// Update name and clear description (must send explicit null on PUT).
	updPlan := workspacePlanState(t, sr, "managed", "Prod Apps Renamed", types.StringNull())
	updated := resource.UpdateResponse{State: created.State}
	r.Update(ctx, resource.UpdateRequest{State: created.State, Plan: tfsdk.Plan{Schema: sr.Schema, Raw: updPlan.Raw}}, &updated)
	assertNoErrors(t, updated.Diagnostics)
	assertNoErrors(t, updated.State.Get(ctx, &got))
	if got.Name.ValueString() != "Prod Apps Renamed" || !got.Description.IsNull() {
		t.Fatalf("expected renamed workspace with cleared description, got %+v", got)
	}
	h.mu.Lock()
	if descVal, present := h.lastUpdateBody["description"]; !present || descVal != nil {
		t.Fatalf("expected PUT payload to send explicit description:null, got %+v", h.lastUpdateBody)
	}
	h.mu.Unlock()

	// Destroy must unbind+delete owned IAM scope, NEVER call workspace DELETE, remove state, and emit warning.
	del := resource.DeleteResponse{State: updated.State}
	r.Delete(ctx, resource.DeleteRequest{State: updated.State}, &del)
	assertNoErrors(t, del.Diagnostics)
	if len(del.Diagnostics.Warnings()) == 0 {
		t.Fatal("expected warning explaining Workspace Service records are non-deletable (HTTP 405)")
	}
	if !del.State.Raw.IsNull() {
		t.Fatal("expected resource removed from Terraform state on destroy")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.scope || h.wsDeletes != 0 {
		t.Fatalf("expected managed IAM scope cleaned and 0 remote workspace DELETE calls, got scope=%v wsDeletes=%d", h.scope, h.wsDeletes)
	}
}

func TestWorkspaceExternalLifecycleNeverWritesIAM(t *testing.T) {
	ctx := context.Background()
	r, sr, h := newWorkspaceHarness(t, true)
	h.resources = []iam.IAMScopeResource{{ResourceType: "other_resource", ResourceID: "ext-1"}}

	plan := workspacePlanState(t, sr, "external", "External Apps", types.StringNull())
	created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
	assertNoErrors(t, created.Diagnostics)

	var got workspaceModel
	assertNoErrors(t, created.State.Get(ctx, &got))
	if got.ScopeOwned.ValueBool() || got.ScopeBindingReady.ValueBool() {
		t.Fatalf("external scope should not be owned or bound yet: %+v", got)
	}

	del := resource.DeleteResponse{State: created.State}
	r.Delete(ctx, resource.DeleteRequest{State: created.State}, &del)
	assertNoErrors(t, del.Diagnostics)
	if len(del.Diagnostics.Warnings()) == 0 {
		t.Fatal("expected non-deletable warning on external workspace destroy")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.iamWrites != 0 || !h.scope || h.wsDeletes != 0 {
		t.Fatalf("external lifecycle must never write IAM or call workspace DELETE: iamWrites=%d scope=%v wsDeletes=%d", h.iamWrites, h.scope, h.wsDeletes)
	}
}

func TestWorkspaceManagedDestroyRefusesSharedScope(t *testing.T) {
	ctx := context.Background()
	r, sr, h := newWorkspaceHarness(t, false)
	plan := workspacePlanState(t, sr, "managed", "Shared Guard", types.StringNull())
	created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
	assertNoErrors(t, created.Diagnostics)

	h.mu.Lock()
	h.resources = append(h.resources, iam.IAMScopeResource{ResourceType: string(iam.ResourceTypeAIRSWorkspace), ResourceID: "11111111-1111-4111-8111-111111111111"})
	beforeIAM := h.iamWrites
	h.mu.Unlock()

	del := resource.DeleteResponse{State: created.State}
	r.Delete(ctx, resource.DeleteRequest{State: created.State}, &del)
	if !del.Diagnostics.HasError() {
		t.Fatal("expected destroy to refuse deleting a shared managed IAM scope")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.iamWrites != beforeIAM || !h.scope {
		t.Fatalf("shared scope must remain untouched: iamWrites=%d before=%d scope=%v", h.iamWrites, beforeIAM, h.scope)
	}
}

func TestWorkspaceUncertainCreateCheckpointsAndRecovery(t *testing.T) {
	t.Run("explicit rejection removes pending state", func(t *testing.T) {
		ctx := context.Background()
		r, sr, h := newWorkspaceHarness(t, false)
		h.rejectScope = true
		plan := workspacePlanState(t, sr, "managed", "Rejected", types.StringNull())
		created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
		r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
		if !created.Diagnostics.HasError() {
			t.Fatal("expected error on rejected scope POST")
		}
		if !created.State.Raw.IsNull() {
			t.Fatal("explicit 400 rejection must remove pending state")
		}
	})

	t.Run("uncertain scope POST recovers via ownership token", func(t *testing.T) {
		ctx := context.Background()
		r, sr, h := newWorkspaceHarness(t, false)
		h.ambiguousScope = true
		plan := workspacePlanState(t, sr, "managed", "Recover Scope", types.StringNull())
		created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
		r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
		if !created.Diagnostics.HasError() {
			t.Fatal("expected error on uncertain scope POST")
		}
		var partial workspaceModel
		assertNoErrors(t, created.State.Get(ctx, &partial))
		if partial.ProvisioningStage.ValueString() != "scope_create_uncertain" || partial.ScopeOwnershipToken.ValueString() == "" {
			t.Fatalf("expected scope_create_uncertain checkpoint with token, got %+v", partial)
		}

		// Subsequent Update resumes without replaying scope POST.
		h.mu.Lock()
		h.ambiguousScope = false
		h.mu.Unlock()
		updated := resource.UpdateResponse{State: created.State}
		r.Update(ctx, resource.UpdateRequest{State: created.State, Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &updated)
		assertNoErrors(t, updated.Diagnostics)
		assertNoErrors(t, updated.State.Get(ctx, &partial))
		if partial.ProvisioningStage.ValueString() != "ready" || partial.ID.ValueString() != testWorkspaceUUID || !partial.ScopeBindingReady.ValueBool() {
			t.Fatalf("failed to resume uncertain scope creation: %+v", partial)
		}
	})

	t.Run("uncertain workspace POST reconciles via paginated list", func(t *testing.T) {
		ctx := context.Background()
		r, sr, h := newWorkspaceHarness(t, false)
		h.ambiguousCreate = true
		plan := workspacePlanState(t, sr, "managed", "Recover WS", types.StringNull())
		created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
		r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
		if !created.Diagnostics.HasError() {
			t.Fatal("expected error on uncertain workspace POST")
		}
		var partial workspaceModel
		assertNoErrors(t, created.State.Get(ctx, &partial))
		if partial.ProvisioningStage.ValueString() != "workspace_create_uncertain" {
			t.Fatalf("expected workspace_create_uncertain checkpoint, got %+v", partial)
		}

		h.mu.Lock()
		h.ambiguousCreate = false
		beforeWS := h.wsWrites
		h.mu.Unlock()

		updated := resource.UpdateResponse{State: created.State}
		r.Update(ctx, resource.UpdateRequest{State: created.State, Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &updated)
		assertNoErrors(t, updated.Diagnostics)
		assertNoErrors(t, updated.State.Get(ctx, &partial))
		if partial.ProvisioningStage.ValueString() != "ready" || partial.ID.ValueString() != testWorkspaceUUID {
			t.Fatalf("failed to reconcile uncertain workspace creation: %+v", partial)
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.wsWrites != beforeWS {
			t.Fatalf("reconciliation must not replay workspace POST: before=%d after=%d", beforeWS, h.wsWrites)
		}
	})
}

func TestWorkspaceImportExternalAndManaged(t *testing.T) {
	ctx := context.Background()
	r, sr, h := newWorkspaceHarness(t, true)
	h.workspaces[testWorkspaceUUID] = map[string]any{
		"id":          testWorkspaceUUID,
		"name":        "Imported",
		"description": "from scm",
		"scope_name":  "tf_apps",
		"is_default":  false,
		"status":      "active",
		"tsg_id":      "123",
		"created_at":  "2026-10-03T00:00:00Z",
		"updated_at":  "2026-10-03T00:00:00Z",
		"created_by":  "svc@example.com",
	}
	h.resources = []iam.IAMScopeResource{{ResourceType: string(iam.ResourceTypeAIRSWorkspace), ResourceID: testWorkspaceUUID}}

	// External UUID-only import.
	imp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testWorkspaceUUID}, &imp)
	assertNoErrors(t, imp.Diagnostics)
	var got workspaceModel
	assertNoErrors(t, imp.State.Get(ctx, &got))
	if got.ScopeManagement.ValueString() != "external" || got.ScopeOwned.ValueBool() || !got.ScopeBindingReady.ValueBool() {
		t.Fatalf("unexpected external import state: %+v", got)
	}

	// Managed import with dedicated canonical binding.
	impManaged := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "managed/" + testWorkspaceUUID + "/tf_apps"}, &impManaged)
	assertNoErrors(t, impManaged.Diagnostics)
	assertNoErrors(t, impManaged.State.Get(ctx, &got))
	if got.ScopeManagement.ValueString() != "managed" || !got.ScopeOwned.ValueBool() || !got.ScopeBindingReady.ValueBool() {
		t.Fatalf("unexpected managed import state: %+v", got)
	}

	// Managed import refuses shared scope.
	h.resources = append(h.resources, iam.IAMScopeResource{ResourceType: string(iam.ResourceTypeAIRSWorkspace), ResourceID: "11111111-1111-4111-8111-111111111111"})
	impBad := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "managed/" + testWorkspaceUUID + "/tf_apps"}, &impBad)
	if !impBad.Diagnostics.HasError() {
		t.Fatal("managed import must refuse shared scope")
	}
}

func TestWorkspaceDataSources(t *testing.T) {
	ctx := context.Background()
	r, _, h := newWorkspaceHarness(t, true)
	h.workspaces[testWorkspaceUUID] = map[string]any{
		"id":          testWorkspaceUUID,
		"name":        "Default Workspace",
		"description": "Primary",
		"scope_name":  "ws_default",
		"is_default":  true,
		"status":      "active",
		"tsg_id":      "123",
		"created_at":  "2026-10-03T00:00:00Z",
		"updated_at":  nil,
		"created_by":  "system",
	}

	// Singular by id.
	ds := &workspaceDataSource{client: r.client}
	var sr datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &sr)
	cfg := tfsdk.State{Schema: sr.Schema}
	assertNoErrors(t, cfg.Set(ctx, workspaceDataSourceModel{
		ID:          types.StringValue(testWorkspaceUUID),
		ExactName:   types.StringNull(),
		Name:        types.StringNull(),
		Description: types.StringNull(),
		ScopeName:   types.StringNull(),
		IsDefault:   types.BoolNull(),
		Status:      types.StringNull(),
		TSGID:       types.StringNull(),
		CreatedAt:   types.StringNull(),
		UpdatedAt:   types.StringNull(),
		CreatedBy:   types.StringNull(),
	}))
	rr := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &rr)
	assertNoErrors(t, rr.Diagnostics)
	var out workspaceDataSourceModel
	assertNoErrors(t, rr.State.Get(ctx, &out))
	if out.Name.ValueString() != "Default Workspace" || !out.IsDefault.ValueBool() || !out.UpdatedAt.IsNull() {
		t.Fatalf("unexpected singular workspace data source result: %+v", out)
	}

	// Singular by exact_name.
	assertNoErrors(t, cfg.Set(ctx, workspaceDataSourceModel{
		ID:        types.StringNull(),
		ExactName: types.StringValue("Default Workspace"),
	}))
	rr2 := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &rr2)
	assertNoErrors(t, rr2.Diagnostics)
	assertNoErrors(t, rr2.State.Get(ctx, &out))
	if out.ID.ValueString() != testWorkspaceUUID {
		t.Fatalf("exact_name lookup returned wrong workspace: %+v", out)
	}

	// Plural list.
	lds := &workspacesDataSource{client: r.client}
	var lsr datasource.SchemaResponse
	lds.Schema(ctx, datasource.SchemaRequest{}, &lsr)
	lcfg := tfsdk.State{Schema: lsr.Schema}
	assertNoErrors(t, lcfg.Set(ctx, workspacesDataSourceModel{
		Limit:      types.Int64Value(20),
		Offset:     types.Int64Null(),
		Name:       types.StringValue("Default"),
		ExactName:  types.StringNull(),
		Items:      types.ListNull(types.ObjectType{AttrTypes: workspaceSummaryAttrTypes()}),
		TotalCount: types.Int64Null(),
	}))
	lrr := datasource.ReadResponse{State: tfsdk.State{Schema: lsr.Schema}}
	lds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: lsr.Schema, Raw: lcfg.Raw}}, &lrr)
	assertNoErrors(t, lrr.Diagnostics)
	var lout workspacesDataSourceModel
	assertNoErrors(t, lrr.State.Get(ctx, &lout))
	if lout.TotalCount.ValueInt64() != 1 || len(lout.Items.Elements()) != 1 {
		t.Fatalf("unexpected plural workspaces result: total=%v items=%d", lout.TotalCount, len(lout.Items.Elements()))
	}

	// Singular errors: not found, invalid UUID, and ambiguous exact_name.
	assertNoErrors(t, cfg.Set(ctx, workspaceDataSourceModel{
		ID:        types.StringValue("not-a-uuid"),
		ExactName: types.StringNull(),
	}))
	rrBadUUID := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &rrBadUUID)
	if !rrBadUUID.Diagnostics.HasError() {
		t.Fatal("expected error for invalid UUID in data.prisma-airs_workspace")
	}

	assertNoErrors(t, cfg.Set(ctx, workspaceDataSourceModel{
		ID:        types.StringNull(),
		ExactName: types.StringValue("Missing Workspace"),
	}))
	rrMiss := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &rrMiss)
	if !rrMiss.Diagnostics.HasError() {
		t.Fatal("expected error when exact_name matches no workspace")
	}

	h.workspaces["11111111-1111-4111-8111-111111111111"] = map[string]any{
		"id":          "11111111-1111-4111-8111-111111111111",
		"name":        "Default Workspace",
		"description": nil,
		"scope_name":  "ws_default_2",
		"is_default":  false,
		"status":      "active",
		"tsg_id":      "123",
		"created_at":  "2026-10-03T00:00:00Z",
		"updated_at":  nil,
		"created_by":  "system",
	}
	assertNoErrors(t, cfg.Set(ctx, workspaceDataSourceModel{
		ID:        types.StringNull(),
		ExactName: types.StringValue("Default Workspace"),
	}))
	rrDup := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &rrDup)
	if !rrDup.Diagnostics.HasError() {
		t.Fatal("expected error when exact_name matches multiple workspaces")
	}
	_ = attr.Value(nil)
}

func TestWorkspaceMissingScopeModifyPlan(t *testing.T) {
	for _, mode := range []string{"managed", "external"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			r, sr, h := newWorkspaceHarness(t, mode == "external")
			plan := workspacePlanState(t, sr, mode, "Scoped App", types.StringNull())
			created := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}, &created)
			assertNoErrors(t, created.Diagnostics)

			h.mu.Lock()
			h.scope = false
			beforeIAM := h.iamWrites
			h.mu.Unlock()

			read := resource.ReadResponse{State: created.State}
			r.Read(ctx, resource.ReadRequest{State: created.State}, &read)
			assertNoErrors(t, read.Diagnostics)

			mod := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: plan.Raw}}
			r.ModifyPlan(ctx, resource.ModifyPlanRequest{State: read.State, Plan: mod.Plan}, &mod)
			if mod.Diagnostics.HasError() != (mode == "external") {
				t.Fatalf("unexpected ModifyPlan error state for %s: %v", mode, mod.Diagnostics)
			}
			if (len(mod.RequiresReplace) > 0) != (mode == "managed") {
				t.Fatalf("unexpected RequiresReplace for %s: %v", mode, mod.RequiresReplace)
			}
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.iamWrites != beforeIAM {
				t.Fatal("read/plan must never mutate IAM")
			}
		})
	}
}

func TestWorkspaceMoveStateSkipsOtherResources(t *testing.T) {
	ctx := context.Background()
	r := &workspaceResource{}
	mover := r.MoveState(ctx)[0].StateMover
	for _, tc := range []resource.MoveStateRequest{
		{SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs", SourceTypeName: "prisma-airs_runtime_custom_topic", SourceSchemaVersion: 0},
		{SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs", SourceTypeName: "prisma-airs_gateway_workspace", SourceSchemaVersion: 1},
		{SourceProviderAddress: "registry.terraform.io/other/provider", SourceTypeName: "prisma-airs_gateway_workspace", SourceSchemaVersion: 0},
	} {
		var resp resource.MoveStateResponse
		mover(ctx, tc, &resp)
		if resp.Diagnostics.HasError() || resp.TargetState.Raw.Type() != nil {
			t.Fatalf("expected StateMover to skip %+v, got diags=%v state=%v", tc, resp.Diagnostics, resp.TargetState)
		}
	}
}
