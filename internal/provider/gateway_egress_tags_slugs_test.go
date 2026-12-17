package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestGatewayEgressAllowlistTagsAndCustomSlugs(t *testing.T) {
	const wsUUID = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"
	const egressUUID = "22222222-2222-4222-8222-222222222222"

	var mu sync.Mutex
	egressEntries := map[string]map[string]any{}
	integrations := map[string]map[string]any{}
	providers := map[string]map[string]any{}
	intCreates, provCreates := 0, 0
	var lastIntTagsQuery string
	var lastIntPutBody map[string]any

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

		switch {
		// Egress allowlist (admin plane).
		case r.URL.Path == "/admin/egress-allowlist" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			rec := map[string]any{
				"id":              egressUUID,
				"organisation_id": "org-1",
				"domain":          b["domain"],
				"description":     b["description"],
				"status":          "active",
				"created_by":      "svc@example.com",
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T00:00:00Z",
				"object":          "egress-allowlist",
			}
			egressEntries[egressUUID] = rec
			send(map[string]any{"id": egressUUID, "domain": b["domain"], "object": "egress-allowlist"})
		case r.URL.Path == "/admin/egress-allowlist" && r.Method == http.MethodGet:
			rows := make([]map[string]any, 0, len(egressEntries))
			for _, rec := range egressEntries {
				rows = append(rows, rec)
			}
			send(map[string]any{"object": "list", "total": len(rows), "data": rows})
		case r.URL.Path == "/admin/egress-allowlist/"+egressUUID:
			rec, ok := egressEntries[egressUUID]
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
				if v, ok := b["domain"]; ok {
					rec["domain"] = v
				}
				if v, ok := b["description"]; ok {
					rec["description"] = v
				}
				send(map[string]any{"success": true})
			case http.MethodDelete:
				delete(egressEntries, egressUUID)
				send(map[string]any{"success": true})
			}

		// Integrations (admin plane) with tags + optional slug.
		case r.URL.Path == "/admin/integrations" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			intCreates++
			id := fmt.Sprintf("int-%d", intCreates)
			slug, _ := b["slug"].(string)
			if slug == "" {
				slug = "server-slug-" + id
			}
			rec := map[string]any{
				"id":              id,
				"slug":            slug,
				"name":            b["name"],
				"ai_provider_id":  b["ai_provider_id"],
				"status":          "active",
				"organisation_id": "org-1",
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T00:00:00Z",
			}
			if tags, exists := b["tags"]; exists && tags != nil {
				rec["tags"] = tags
			}
			integrations[id] = rec
			send(map[string]any{"id": id, "slug": slug})
		case r.URL.Path == "/admin/integrations" && r.Method == http.MethodGet:
			lastIntTagsQuery = r.URL.Query().Get("tags")
			rows := make([]map[string]any, 0, len(integrations))
			for _, rec := range integrations {
				rows = append(rows, rec)
			}
			send(map[string]any{"object": "list", "total": len(rows), "data": rows})
		case strings.HasPrefix(r.URL.Path, "/admin/integrations/"):
			id := strings.TrimPrefix(r.URL.Path, "/admin/integrations/")
			rec, ok := integrations[id]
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
				lastIntPutBody = b
				if name, ok := b["name"]; ok {
					rec["name"] = name
				}
				if tags, exists := b["tags"]; exists {
					if tags == nil {
						delete(rec, "tags")
					} else {
						rec["tags"] = tags
					}
				}
				send(map[string]any{"id": id})
			case http.MethodDelete:
				delete(integrations, id)
				send(map[string]any{"success": true})
			}

		// Providers (data plane) with optional slug.
		case r.URL.Path == "/data/providers" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			provCreates++
			id := fmt.Sprintf("prv-%d", provCreates)
			slug, _ := b["slug"].(string)
			if slug == "" {
				nameStr, _ := b["name"].(string)
				slug = "auto-" + strings.ToLower(strings.ReplaceAll(nameStr, " ", "-"))
			}
			rec := map[string]any{
				"id":              id,
				"slug":            slug,
				"name":            b["name"],
				"integration_id":  b["integration_id"],
				"workspace_id":    b["workspace_id"],
				"status":          "active",
				"organisation_id": "org-1",
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T00:00:00Z",
			}
			providers[id] = rec
			send(map[string]any{"id": id, "slug": slug})
		case strings.HasPrefix(r.URL.Path, "/data/providers/"):
			id := strings.TrimPrefix(r.URL.Path, "/data/providers/")
			rec, ok := providers[id]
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
				if name, ok := b["name"]; ok {
					rec["name"] = name
				}
				send(map[string]any{"id": id})
			case http.MethodDelete:
				delete(providers, id)
				send(map[string]any{"success": true})
			}
		default:
			t.Errorf("unexpected route %s %s?%s", r.Method, r.URL.Path, url.Values(r.URL.Query()).Encode())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	base := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  gateway {
    data_endpoint  = %q
    admin_endpoint = %q
  }
}
`, srv.URL+"/token", srv.URL+"/data", srv.URL+"/admin")

	step1 := base + fmt.Sprintf(`
resource "prisma-airs_gateway_egress_allowlist" "openai" {
  domain      = "api.openai.com"
  description = "Primary OpenAI API"
}

data "prisma-airs_gateway_egress_allowlists" "all" {
  search     = "openai"
  depends_on = [prisma-airs_gateway_egress_allowlist.openai]
}

resource "prisma-airs_gateway_integration" "openai" {
  name           = "OpenAI"
  slug           = "custom-openai-int"
  ai_provider_id = "prov-family-1"
  tags = {
    env  = "prod"
    team = "sec"
  }
}

data "prisma-airs_gateway_integrations" "filtered" {
  tags = {
    env = "prod"
  }
  depends_on = [prisma-airs_gateway_integration.openai]
}

resource "prisma-airs_gateway_provider" "ws_openai" {
  name           = "Workspace OpenAI"
  slug           = "custom-ws-openai"
  workspace_id   = %q
  integration_id = prisma-airs_gateway_integration.openai.id
}

resource "prisma-airs_gateway_provider" "ws_openai_auto" {
  name           = "Workspace OpenAI Auto"
  workspace_id   = %q
  integration_id = prisma-airs_gateway_integration.openai.id
}
`, wsUUID, wsUUID)

	step2ClearTagsAndDesc := base + fmt.Sprintf(`
resource "prisma-airs_gateway_egress_allowlist" "openai" {
  domain = "*.openai.com"
}

resource "prisma-airs_gateway_integration" "openai" {
  name           = "OpenAI"
  slug           = "custom-openai-int"
  ai_provider_id = "prov-family-1"
}

resource "prisma-airs_gateway_provider" "ws_openai" {
  name           = "Workspace OpenAI"
  slug           = "custom-ws-openai-v2"
  workspace_id   = %q
  integration_id = prisma-airs_gateway_integration.openai.id
}

resource "prisma-airs_gateway_provider" "ws_openai_auto" {
  name           = "Workspace OpenAI Auto"
  workspace_id   = %q
  integration_id = prisma-airs_gateway_integration.openai.id
}
`, wsUUID, wsUUID)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_gateway_egress_allowlist.openai", "id", egressUUID),
					resource.TestCheckResourceAttr("data.prisma-airs_gateway_egress_allowlists.all", "total_count", "1"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_integration.openai", "slug", "custom-openai-int"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_integration.openai", "tags.env", "prod"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_provider.ws_openai", "slug", "custom-ws-openai"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_provider.ws_openai_auto", "slug", "auto-workspace-openai-auto"),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						if lastIntTagsQuery != `{"env":"prod"}` {
							return fmt.Errorf("expected integrations list query tags={\"env\":\"prod\"}, got %q", lastIntTagsQuery)
						}
						return nil
					},
				),
			},
			{
				Config:   step1,
				PlanOnly: true,
			},
			{
				Config: step2ClearTagsAndDesc,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("prisma-airs_gateway_egress_allowlist.openai", "description"),
					resource.TestCheckNoResourceAttr("prisma-airs_gateway_integration.openai", "tags.%"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_provider.ws_openai", "slug", "custom-ws-openai-v2"),
					resource.TestCheckResourceAttr("prisma-airs_gateway_provider.ws_openai_auto", "slug", "auto-workspace-openai-auto"),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						if v, present := lastIntPutBody["tags"]; !present || v != nil {
							return fmt.Errorf("expected removing tags to send tags:null on PUT, got %+v", lastIntPutBody)
						}
						if provCreates != 3 || intCreates != 1 {
							return fmt.Errorf("expected custom provider slug change to replace only ws_openai: provCreates=%d intCreates=%d", provCreates, intCreates)
						}
						return nil
					},
				),
			},
			{
				Config:   step2ClearTagsAndDesc,
				PlanOnly: true,
			},
		},
	})
}
