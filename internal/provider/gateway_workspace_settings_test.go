package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestGatewayWorkspaceSettingsTerraformLifecycle(t *testing.T) {
	var mu sync.Mutex
	scopeExists := false
	scopeDesc := ""
	var bindings []any
	wsActive := false
	wsName := "Gateway Settings App"
	var gwIcon any
	var gwDefaults any
	var gwRateLimits any
	var gwUsageLimits any
	gwDeletes := 0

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
			return map[string]any{"name": "tf_gw_settings_ws", "description": scopeDesc, "resources": bs, "tsg_id": "123", "id": "tf_gw_settings_ws:123"}
		}
		wsServiceJSON := func() map[string]any {
			return map[string]any{
				"id":          gatewayWorkspaceFixtureID,
				"name":        wsName,
				"description": nil,
				"scope_name":  "tf_gw_settings_ws",
				"is_default":  false,
				"status":      "active",
				"tsg_id":      "123",
				"created_at":  "2026-10-03T00:00:00Z",
				"updated_at":  "2026-10-03T00:00:00Z",
				"created_by":  "ssw-consumer",
			}
		}
		gwWSJSON := func() map[string]any {
			// Mirror live Gateway Admin behavior: when icon is non-empty, Gateway Admin
			// decorates name with "<icon> <name>" while Workspace Service keeps plain name.
			decoratedName := wsName
			if iconStr, ok := gwIcon.(string); ok && iconStr != "" {
				decoratedName = iconStr + " " + wsName
			}
			return map[string]any{
				"id":              gatewayWorkspaceFixtureID,
				"slug":            "ws-gw-sett-123456",
				"name":            decoratedName,
				"scope_name":      "tf_gw_settings_ws",
				"description":     nil,
				"icon":            gwIcon,
				"defaults":        gwDefaults,
				"usage_limits":    gwUsageLimits,
				"rate_limits":     gwRateLimits,
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T01:00:00Z",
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
		case r.URL.Path == "/iam/scopes/tf_gw_settings_ws":
			if !scopeExists {
				absent()
				return
			}
			if r.Method == http.MethodDelete {
				scopeExists = false
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.Method == http.MethodPut {
				var b map[string]any
				_ = json.NewDecoder(r.Body).Decode(&b)
				bindings, _ = b["resources"].([]any)
			}
			send(scopeJSON())
		case r.URL.Path == "/ws/workspaces" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			wsName, _ = b["name"].(string)
			wsActive = true
			send(wsServiceJSON())
		case r.URL.Path == "/ws/workspaces/"+gatewayWorkspaceFixtureID:
			if !wsActive {
				absent()
				return
			}
			send(wsServiceJSON())
		case r.URL.Path == "/admin/workspaces/"+gatewayWorkspaceFixtureID:
			if !wsActive {
				absent()
				return
			}
			if r.Method == http.MethodDelete {
				gwDeletes++
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			if r.Method == http.MethodPut {
				var b map[string]any
				_ = json.NewDecoder(r.Body).Decode(&b)
				if v, ok := b["icon"]; ok {
					gwIcon = v
				}
				if v, ok := b["defaults"]; ok {
					gwDefaults = v
				}
				if v, ok := b["rate_limits"]; ok {
					gwRateLimits = v
				}
				if v, ok := b["usage_limits"]; ok {
					gwUsageLimits = v
				}
				send(map[string]any{})
				return
			}
			send(gwWSJSON())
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

resource "prisma-airs_workspace" "app" {
  name             = "Gateway Settings App"
  scope_name       = "tf_gw_settings_ws"
  scope_management = "managed"
}
`, srv.URL+"/token", srv.URL+"/ws", srv.URL+"/iam", srv.URL+"/data", srv.URL+"/admin")

	step1Create := providerCfg + `
resource "prisma-airs_gateway_workspace_settings" "app" {
  workspace_id = prisma-airs_workspace.app.id
  icon         = "rocket"
  defaults = {
    metadata = {
      team = "platform"
      env  = "prod"
    }
  }
  rate_limits = [
    {
      type  = "requests"
      unit  = "rpm"
      value = 60
    }
  ]
  usage_limits = [
    {
      type         = "tokens"
      credit_limit = 50000
    }
  ]
}
`

	step2Update := providerCfg + `
resource "prisma-airs_gateway_workspace_settings" "app" {
  workspace_id = prisma-airs_workspace.app.id
  icon         = "rocket"
  defaults = {
    config_id = "cfg-uuid-1"
    metadata = {
      team        = "security"
      cost_center = "ai"
    }
  }
  rate_limits = [
    {
      type  = "requests"
      unit  = "rpm"
      value = 120
    }
  ]
  usage_limits = [
    {
      type         = "tokens"
      credit_limit = 75000
    }
  ]
}
`

	step3ClearPartial := providerCfg + `
resource "prisma-airs_gateway_workspace_settings" "app" {
  workspace_id = prisma-airs_workspace.app.id
  defaults = {
    metadata = {
      team = "security"
    }
  }
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1Create,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_workspace.app", "name", "Gateway Settings App"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "id", gatewayWorkspaceFixtureID),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "slug", "ws-gw-sett-123456"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "icon", "rocket"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "defaults.metadata.team", "platform"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "rate_limits.0.value", "60"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "usage_limits.0.credit_limit", "50000"),
				),
			},
			{
				Config:   step1Create,
				PlanOnly: true,
			},
			{
				Config: step2Update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "defaults.config_id", "cfg-uuid-1"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "defaults.metadata.team", "security"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "defaults.metadata.cost_center", "ai"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "rate_limits.0.value", "120"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "usage_limits.0.credit_limit", "75000"),
				),
			},
			{
				ResourceName:      "prisma-airs_gateway_workspace_settings.app",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: step3ClearPartial,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("prisma-airs_gateway_workspace_settings.app", "icon"),
					resource.TestCheckNoResourceAttr("prisma-airs_gateway_workspace_settings.app", "defaults.config_id"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_workspace_settings.app", "defaults.metadata.team", "security"),
					resource.TestCheckNoResourceAttr("prisma-airs_gateway_workspace_settings.app", "rate_limits.#"),
					resource.TestCheckNoResourceAttr("prisma-airs_gateway_workspace_settings.app", "usage_limits.#"),
				),
			},
			{
				Config:   step3ClearPartial,
				PlanOnly: true,
			},
		},
		CheckDestroy: func(*terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if gwDeletes != 0 {
				return fmt.Errorf("gateway_workspace_settings destroy must never DELETE workspace; got %d calls", gwDeletes)
			}
			if d, ok := gwDefaults.(map[string]any); ok {
				if d["config_id"] != nil {
					return fmt.Errorf("defaults.config_id not cleared on destroy: %#v", d)
				}
				if meta, ok := d["metadata"].(map[string]any); ok && len(meta) > 0 {
					return fmt.Errorf("defaults.metadata not cleared on destroy: %#v", d)
				}
			}
			return nil
		},
	})
}
