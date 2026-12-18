package provider_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cdot65/prisma-airs-provider/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestPlatformWorkspaceMoveResourceStateProtocol(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(provider.New("test")())()
	schemas, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if schemas.ResourceSchemas["prisma-airs_workspace"] == nil {
		t.Fatal("missing prisma-airs_workspace resource schema")
	}

	t.Run("lossless move without gateway settings", func(t *testing.T) {
		raw := `{"id":"67dc591a-9bdf-4460-ac93-ab6e3c1ae250","name":"Application","scope_name":"tf_apps","scope_management":"managed","description":"prod","icon":null,"defaults":null,"rate_limits":null,"usage_limits":null,"scope_ownership_token":"tok123","scope_owned":true,"scope_binding_ready":true,"provisioning_stage":"ready","slug":"stable-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z"}`
		resp, err := server.MoveResourceState(ctx, &tfprotov6.MoveResourceStateRequest{
			SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs",
			SourceTypeName:        "prisma-airs_gateway_workspace",
			SourceSchemaVersion:   0,
			SourceState:           &tfprotov6.RawState{JSON: []byte(raw)},
			TargetTypeName:        "prisma-airs_workspace",
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range resp.Diagnostics {
			if d.Severity == tfprotov6.DiagnosticSeverityError {
				t.Fatalf("unexpected MoveResourceState error: %s: %s", d.Summary, d.Detail)
			}
			if d.Severity == tfprotov6.DiagnosticSeverityWarning {
				t.Fatalf("did not expect Gateway settings warning when none were set: %s: %s", d.Summary, d.Detail)
			}
		}
		val, err := resp.TargetState.Unmarshal(schemas.ResourceSchemas["prisma-airs_workspace"].ValueType())
		if err != nil {
			t.Fatalf("failed to unmarshal moved target state: %v", err)
		}
		var attrs map[string]tftypes.Value
		if err := val.As(&attrs); err != nil {
			t.Fatalf("failed to decode moved attributes: %v", err)
		}
		checkStr := func(key, want string) {
			t.Helper()
			var got string
			if err := attrs[key].As(&got); err != nil || got != want {
				t.Errorf("moved %s = %q (err=%v), want %q", key, got, err, want)
			}
		}
		checkStr("id", "67dc591a-9bdf-4460-ac93-ab6e3c1ae250")
		checkStr("name", "Application")
		checkStr("description", "prod")
		checkStr("scope_name", "tf_apps")
		checkStr("scope_management", "managed")
		checkStr("scope_ownership_token", "tok123")
		checkStr("provisioning_stage", "ready")
		checkStr("status", "active")
		checkStr("created_at", "2026-10-03T00:00:00Z")
		checkStr("updated_at", "2026-10-03T00:00:00Z")
		var owned bool
		if err := attrs["scope_owned"].As(&owned); err != nil || !owned {
			t.Errorf("moved scope_owned = %v (err=%v), want true", owned, err)
		}
	})

	t.Run("warns when legacy gateway settings were present", func(t *testing.T) {
		raw := `{"id":"67dc591a-9bdf-4460-ac93-ab6e3c1ae250","name":"Application","scope_name":"tf_apps","scope_management":"managed","description":"prod","icon":"rocket","defaults":{"config_id":"cfg-1","metadata":null},"rate_limits":[{"type":"requests","unit":"rpm","value":60}],"usage_limits":null,"scope_ownership_token":"tok123","scope_owned":true,"scope_binding_ready":true,"provisioning_stage":"ready","slug":"stable-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z"}`
		resp, err := server.MoveResourceState(ctx, &tfprotov6.MoveResourceStateRequest{
			SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs",
			SourceTypeName:        "prisma-airs_gateway_workspace",
			SourceSchemaVersion:   0,
			SourceState:           &tfprotov6.RawState{JSON: []byte(raw)},
			TargetTypeName:        "prisma-airs_workspace",
		})
		if err != nil {
			t.Fatal(err)
		}
		var warned bool
		for _, d := range resp.Diagnostics {
			if d.Severity == tfprotov6.DiagnosticSeverityError {
				t.Fatalf("unexpected MoveResourceState error: %s: %s", d.Summary, d.Detail)
			}
			if d.Severity == tfprotov6.DiagnosticSeverityWarning && strings.Contains(d.Detail, "icon") && strings.Contains(d.Detail, "defaults") && strings.Contains(d.Detail, "rate_limits") && strings.Contains(d.Detail, "prisma-airs_gateway_workspace_settings") {
				warned = true
			}
		}
		if !warned {
			t.Fatalf("expected warning mentioning dropped Gateway settings, got %+v", resp.Diagnostics)
		}
	})
}

func TestPlatformWorkspaceTerraformLifecycleAndMovedFromGateway(t *testing.T) {
	var mu sync.Mutex
	scopeExists := false
	scopeDesc := ""
	var bindings []any
	wsActive := false
	wsName := "Application"
	var wsDesc any
	gwCreates, wsCreates, wsDeletes, scopeDeletes := 0, 0, 0, 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		send := func(v any) {
			if err := json.NewEncoder(w).Encode(v); err != nil {
				t.Error(err)
			}
		}
		absent := func() { w.WriteHeader(http.StatusNotFound); send(map[string]any{"message": "not found"}) }
		scopeJSON := func() map[string]any {
			bs := bindings
			if bs == nil {
				bs = []any{}
			}
			return map[string]any{"name": "tf_moved_ws", "description": scopeDesc, "resources": bs, "tsg_id": "123", "id": "tf_moved_ws:123"}
		}
		wsServiceJSON := func() map[string]any {
			return map[string]any{
				"id":          gatewayWorkspaceFixtureID,
				"name":        wsName,
				"description": wsDesc,
				"scope_name":  "tf_moved_ws",
				"is_default":  false,
				"status":      "active",
				"tsg_id":      "123",
				"created_at":  "2026-10-03T00:00:00Z",
				"updated_at":  "2026-10-03T00:00:00Z",
				"created_by":  "svc@example.com",
			}
		}
		gwWSJSON := func() map[string]any {
			return map[string]any{
				"id":              gatewayWorkspaceFixtureID,
				"slug":            "stable-slug",
				"name":            wsName,
				"scope_name":      "tf_moved_ws",
				"description":     wsDesc,
				"icon":            nil,
				"defaults":        nil,
				"usage_limits":    nil,
				"rate_limits":     nil,
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T00:00:00Z",
				"status":          "active",
				"object":          "workspace",
				"organisation_id": "123",
				"is_default":      0,
			}
		}

		switch {
		case r.URL.Path == "/token":
			send(map[string]any{"access_token": "fixture", "expires_in": 3600})
		case r.URL.Path == "/iam/scopes" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			scopeExists = true
			scopeDesc, _ = b["description"].(string)
			bindings = nil
			send(scopeJSON())
		case r.URL.Path == "/iam/scopes/tf_moved_ws":
			if !scopeExists {
				absent()
				return
			}
			if r.Method == http.MethodDelete {
				scopeExists = false
				scopeDeletes++
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.Method == http.MethodPut {
				var b map[string]any
				_ = json.NewDecoder(r.Body).Decode(&b)
				bindings, _ = b["resources"].([]any)
			}
			send(scopeJSON())
		case r.URL.Path == "/admin/workspaces" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			wsName, _ = b["name"].(string)
			wsDesc = b["description"]
			wsActive = true
			gwCreates++
			send(gwWSJSON())
		case r.URL.Path == "/admin/workspaces/"+gatewayWorkspaceFixtureID:
			if !wsActive {
				absent()
				return
			}
			send(gwWSJSON())
		case r.URL.Path == "/ws/workspaces" && r.Method == http.MethodPost:
			wsCreates++
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			wsName, _ = b["name"].(string)
			wsDesc = b["description"]
			wsActive = true
			send(wsServiceJSON())
		case r.URL.Path == "/ws/workspaces" && r.Method == http.MethodGet:
			rows := []any{}
			if wsActive {
				rows = append(rows, wsServiceJSON())
			}
			send(map[string]any{"workspaces": rows, "total_count": len(rows), "limit": 20, "offset": 0})
		case r.URL.Path == "/ws/workspaces/"+gatewayWorkspaceFixtureID:
			if r.Header.Get("x-tsg-id") != "" {
				t.Error("Workspace Service request must omit x-tsg-id")
			}
			if r.Method == http.MethodDelete {
				wsDeletes++
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			if !wsActive {
				absent()
				return
			}
			if r.Method == http.MethodPut {
				var b map[string]any
				_ = json.NewDecoder(r.Body).Decode(&b)
				wsName, _ = b["name"].(string)
				wsDesc = b["description"]
			}
			send(wsServiceJSON())
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	providerCfg := fmt.Sprintf(`provider "prisma-airs" {
  client_id                  = "fixture-client"
  client_secret              = "fixture-secret"
  tsg_id                     = "123"
  token_endpoint             = %q
  workspace_service_endpoint = %q
  iam_endpoint               = %q
  gateway {
    data_endpoint  = %q
    admin_endpoint = %q
  }
}
`, srv.URL+"/token", srv.URL+"/ws", srv.URL+"/iam", srv.URL+"/data", srv.URL+"/admin")

	step1Legacy := providerCfg + `
resource "prisma-airs_gateway_workspace" "app" {
  name             = "Application"
  description      = "Legacy description"
  scope_name       = "tf_moved_ws"
  scope_management = "managed"
}
`
	step2Moved := providerCfg + `
moved {
  from = prisma-airs_gateway_workspace.app
  to   = prisma-airs_workspace.app
}

resource "prisma-airs_workspace" "app" {
  name             = "Application"
  description      = "Legacy description"
  scope_name       = "tf_moved_ws"
  scope_management = "managed"
}

data "prisma-airs_workspace" "by_id" {
  id = prisma-airs_workspace.app.id
}

data "prisma-airs_workspaces" "all" {}
`
	step3UpdateAndClearDesc := providerCfg + `
resource "prisma-airs_workspace" "app" {
  name             = "Application Parent"
  scope_name       = "tf_moved_ws"
  scope_management = "managed"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1Legacy,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace.app", "id", gatewayWorkspaceFixtureID),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace.app", "scope_owned", "true"),
				),
			},
			{
				Config: step2Moved,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_workspace.app", "id", gatewayWorkspaceFixtureID),
					resource.TestCheckResourceAttr("prisma-airs_workspace.app", "scope_owned", "true"),
					resource.TestCheckResourceAttr("prisma-airs_workspace.app", "scope_binding_ready", "true"),
					resource.TestCheckResourceAttr("data.prisma-airs_workspace.by_id", "name", "Application"),
					resource.TestCheckResourceAttr("data.prisma-airs_workspaces.all", "total_count", "1"),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						if gwCreates != 1 || wsCreates != 0 || scopeDeletes != 0 {
							return fmt.Errorf("moved {} must not recreate workspace or delete scope: gwCreates=%d wsCreates=%d scopeDeletes=%d", gwCreates, wsCreates, scopeDeletes)
						}
						return nil
					},
				),
			},
			{
				Config: step3UpdateAndClearDesc,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_workspace.app", "id", gatewayWorkspaceFixtureID),
					resource.TestCheckResourceAttr("prisma-airs_workspace.app", "name", "Application Parent"),
					resource.TestCheckNoResourceAttr("prisma-airs_workspace.app", "description"),
				),
			},
			{
				Config:   step3UpdateAndClearDesc,
				PlanOnly: true,
			},
		},
		CheckDestroy: func(*terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if scopeExists || scopeDeletes != 1 || wsDeletes != 0 {
				return fmt.Errorf("destroy must clean owned IAM scope without calling workspace DELETE: scopeExists=%v scopeDeletes=%d wsDeletes=%d", scopeExists, scopeDeletes, wsDeletes)
			}
			return nil
		},
	})
}
