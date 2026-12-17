package platform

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

type accessPolicyHarness struct {
	mu       sync.Mutex
	policies map[string]map[string]any
	nextID   int
	lastList map[string]string
}

func newAccessPolicyHarness(t *testing.T) (*iamAccessPolicyResource, resource.SchemaResponse, *accessPolicyHarness) {
	t.Helper()
	h := &accessPolicyHarness{
		policies: map[string]map[string]any{},
		lastList: map[string]string{},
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
		if r.Header.Get("x-tsg-id") != "123" || r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing IAM headers on %s %s", r.Method, r.URL.Path)
		}
		switch {
		case r.URL.Path == "/iam/access_policies" && r.Method == http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			h.nextID++
			id := "pol-" + string(rune('0'+h.nextID))
			rec := map[string]any{
				"id":                     id,
				"principal":              body["principal"],
				"role":                   body["role"],
				"resource":               body["resource"],
				"principal_type":         "service_account",
				"principal_display_name": "Terraform Runner",
			}
			h.policies[id] = rec
			reply(rec)
		case r.URL.Path == "/iam/access_policies" && r.Method == http.MethodGet:
			roleFilter := r.URL.Query().Get("role")
			principalFilter := r.URL.Query().Get("principal")
			h.lastList = map[string]string{"role": roleFilter, "principal": principalFilter}
			items := make([]map[string]any, 0, len(h.policies))
			for _, rec := range h.policies {
				if roleFilter != "" && rec["role"] != roleFilter {
					continue
				}
				if principalFilter != "" && rec["principal"] != principalFilter {
					continue
				}
				items = append(items, rec)
			}
			reply(map[string]any{"count": len(items), "items": items})
		case strings.HasPrefix(r.URL.Path, "/iam/access_policies/"):
			id := strings.TrimPrefix(r.URL.Path, "/iam/access_policies/")
			rec, ok := h.policies[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				reply(map[string]any{"message": "not found"})
				return
			}
			if r.Method == http.MethodDelete {
				delete(h.policies, id)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			reply(rec)
		default:
			t.Errorf("unexpected IAM route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	rawClient, err := Definition().Configure(product.Credentials{
		ClientID:      "cid",
		ClientSecret:  "sec",
		TsgID:         "123",
		TokenEndpoint: srv.URL + "/token",
		IAMEndpoint:   srv.URL + "/iam",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	res := &iamAccessPolicyResource{client: rawClient.(*Client)}
	var sr resource.SchemaResponse
	res.Schema(context.Background(), resource.SchemaRequest{}, &sr)
	return res, sr, h
}

func accessPolicyState(t *testing.T, sr resource.SchemaResponse, m iamAccessPolicyModel) tfsdk.State {
	t.Helper()
	st := tfsdk.State{Schema: sr.Schema}
	assertNoErrors(t, st.Set(context.Background(), m))
	return st
}

func TestIAMAccessPolicyValidation(t *testing.T) {
	ctx := context.Background()
	r, sr, _ := newAccessPolicyHarness(t)

	cases := []struct {
		name    string
		model   iamAccessPolicyModel
		wantErr bool
	}{
		{
			name: "scope_name valid",
			model: iamAccessPolicyModel{
				Principal:  types.StringValue("svc@example.com"),
				Role:       types.StringValue("superuser"),
				ScopeName:  types.StringValue("tf_apps"),
				TenantRoot: types.BoolNull(),
				Resource:   types.StringNull(),
			},
		},
		{
			name: "tenant_root true valid",
			model: iamAccessPolicyModel{
				Principal:  types.StringValue("svc@example.com"),
				Role:       types.StringValue("view_only_admin"),
				ScopeName:  types.StringNull(),
				TenantRoot: types.BoolValue(true),
				Resource:   types.StringNull(),
			},
		},
		{
			name: "explicit resource PRN valid",
			model: iamAccessPolicyModel{
				Principal:  types.StringValue("svc@example.com"),
				Role:       types.StringValue("custom_role"),
				ScopeName:  types.StringNull(),
				TenantRoot: types.BoolNull(),
				Resource:   types.StringValue("prn:123::::custom"),
			},
		},
		{
			name: "missing target rejected",
			model: iamAccessPolicyModel{
				Principal:  types.StringValue("svc@example.com"),
				Role:       types.StringValue("superuser"),
				ScopeName:  types.StringNull(),
				TenantRoot: types.BoolNull(),
				Resource:   types.StringNull(),
			},
			wantErr: true,
		},
		{
			name: "tenant_root false rejected",
			model: iamAccessPolicyModel{
				Principal:  types.StringValue("svc@example.com"),
				Role:       types.StringValue("superuser"),
				ScopeName:  types.StringNull(),
				TenantRoot: types.BoolValue(false),
				Resource:   types.StringNull(),
			},
			wantErr: true,
		},
		{
			name: "multiple targets rejected",
			model: iamAccessPolicyModel{
				Principal:  types.StringValue("svc@example.com"),
				Role:       types.StringValue("superuser"),
				ScopeName:  types.StringValue("tf_apps"),
				TenantRoot: types.BoolValue(true),
				Resource:   types.StringNull(),
			},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := accessPolicyState(t, sr, tc.model)
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("wantErr=%v, got diagnostics: %v", tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestIAMAccessPolicyLifecycleAndImportInference(t *testing.T) {
	ctx := context.Background()
	r, sr, h := newAccessPolicyHarness(t)

	// 1. Scope target creates prn:123::::tf_apps.
	planScope := accessPolicyState(t, sr, iamAccessPolicyModel{
		ID:                   types.StringUnknown(),
		Principal:            types.StringValue("svc@example.com"),
		Role:                 types.StringValue("superuser"),
		ScopeName:            types.StringValue("tf_apps"),
		TenantRoot:           types.BoolNull(),
		Resource:             types.StringUnknown(),
		PrincipalType:        types.StringUnknown(),
		PrincipalDisplayName: types.StringUnknown(),
	})
	cr := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: planScope.Raw}}, &cr)
	assertNoErrors(t, cr.Diagnostics)

	var got iamAccessPolicyModel
	assertNoErrors(t, cr.State.Get(ctx, &got))
	if got.ID.ValueString() != "pol-1" || got.Resource.ValueString() != "prn:123::::tf_apps" || got.PrincipalType.ValueString() != "service_account" {
		t.Fatalf("unexpected scope policy state: %+v", got)
	}

	// Import infers scope_name for prn:123::::tf_apps.
	impScope := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "pol-1"}, &impScope)
	assertNoErrors(t, impScope.Diagnostics)
	assertNoErrors(t, impScope.State.Get(ctx, &got))
	if got.ScopeName.ValueString() != "tf_apps" || !got.TenantRoot.IsNull() || got.Resource.ValueString() != "prn:123::::tf_apps" {
		t.Fatalf("expected import to infer scope_name=tf_apps, got %+v", got)
	}

	// 2. Tenant root creates prn:123:::: and import infers tenant_root=true.
	planRoot := accessPolicyState(t, sr, iamAccessPolicyModel{
		ID:                   types.StringUnknown(),
		Principal:            types.StringValue("svc@example.com"),
		Role:                 types.StringValue("view_only_admin"),
		ScopeName:            types.StringNull(),
		TenantRoot:           types.BoolValue(true),
		Resource:             types.StringUnknown(),
		PrincipalType:        types.StringUnknown(),
		PrincipalDisplayName: types.StringUnknown(),
	})
	crRoot := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: sr.Schema, Raw: planRoot.Raw}}, &crRoot)
	assertNoErrors(t, crRoot.Diagnostics)
	assertNoErrors(t, crRoot.State.Get(ctx, &got))
	if got.Resource.ValueString() != "prn:123::::" {
		t.Fatalf("expected tenant root PRN prn:123::::, got %q", got.Resource.ValueString())
	}
	impRoot := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: got.ID.ValueString()}, &impRoot)
	assertNoErrors(t, impRoot.Diagnostics)
	assertNoErrors(t, impRoot.State.Get(ctx, &got))
	if !got.TenantRoot.ValueBool() || !got.ScopeName.IsNull() {
		t.Fatalf("expected import to infer tenant_root=true, got %+v", got)
	}

	// 3. Explicit external PRN import leaves scope_name and tenant_root null.
	h.mu.Lock()
	h.policies["pol-ext"] = map[string]any{
		"id":        "pol-ext",
		"principal": "svc@example.com",
		"role":      "custom_role",
		"resource":  "prn:999::::other",
	}
	h.mu.Unlock()
	impExt := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "pol-ext"}, &impExt)
	assertNoErrors(t, impExt.Diagnostics)
	assertNoErrors(t, impExt.State.Get(ctx, &got))
	if !got.ScopeName.IsNull() || !got.TenantRoot.IsNull() || got.Resource.ValueString() != "prn:999::::other" {
		t.Fatalf("unexpected external PRN import state: %+v", got)
	}

	// 4. Delete confirms absence; Read on 404 removes from state.
	del := resource.DeleteResponse{State: cr.State}
	r.Delete(ctx, resource.DeleteRequest{State: cr.State}, &del)
	assertNoErrors(t, del.Diagnostics)
	readGone := resource.ReadResponse{State: cr.State}
	r.Read(ctx, resource.ReadRequest{State: cr.State}, &readGone)
	assertNoErrors(t, readGone.Diagnostics)
	if !readGone.State.Raw.IsNull() {
		t.Fatal("expected 404 on Read to remove policy from Terraform state")
	}
}

func TestIAMAccessPoliciesDataSourceFiltering(t *testing.T) {
	ctx := context.Background()
	r, _, h := newAccessPolicyHarness(t)
	h.policies["pol-a"] = map[string]any{"id": "pol-a", "principal": "svc-a@example.com", "role": "superuser", "resource": "prn:123::::tf_apps"}
	h.policies["pol-b"] = map[string]any{"id": "pol-b", "principal": "svc-a@example.com", "role": "superuser", "resource": "prn:123::::tf_other"}
	h.policies["pol-c"] = map[string]any{"id": "pol-c", "principal": "svc-b@example.com", "role": "view_only_admin", "resource": "prn:123::::tf_apps"}

	ds := &iamAccessPoliciesDataSource{client: r.client}
	var sr datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &sr)

	cfg := tfsdk.State{Schema: sr.Schema}
	assertNoErrors(t, cfg.Set(ctx, iamAccessPoliciesDataSourceModel{
		Role:       types.StringValue("superuser"),
		Principal:  types.StringValue("svc-a@example.com"),
		ScopeName:  types.StringValue("tf_apps"),
		Items:      types.ListNull(types.ObjectType{AttrTypes: accessPolicyItemAttrTypes()}),
		TotalCount: types.Int64Null(),
	}))
	rr := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfg.Raw}}, &rr)
	assertNoErrors(t, rr.Diagnostics)

	var out iamAccessPoliciesDataSourceModel
	assertNoErrors(t, rr.State.Get(ctx, &out))
	if out.TotalCount.ValueInt64() != 1 || len(out.Items.Elements()) != 1 {
		t.Fatalf("expected 1 filtered policy, got total=%v items=%d", out.TotalCount, len(out.Items.Elements()))
	}
	if h.lastList["role"] != "superuser" || h.lastList["principal"] != "svc-a@example.com" {
		t.Fatalf("expected server-side role/principal query params, got %+v", h.lastList)
	}
}
