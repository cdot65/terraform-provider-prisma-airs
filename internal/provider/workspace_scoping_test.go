package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestRuntimeWorkspaceScopingAndCreateGate(t *testing.T) {
	const wsUUID = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"
	var mu sync.Mutex
	var seenHeaders []string
	topics := map[string]map[string]any{}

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
		ws := r.Header.Get("x-workspace-id")
		seenHeaders = append(seenHeaders, fmt.Sprintf("%s %s ws=%s", r.Method, r.URL.Path, ws))

		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/custom-topics"):
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			rec := map[string]any{
				"topic_id":         "topic-ws-1",
				"topic_name":       b["topic_name"],
				"description":      b["description"],
				"examples":         b["examples"],
				"revision":         1,
				"created_ts":       "2026-10-03T00:00:00Z",
				"last_modified_ts": "2026-10-03T00:00:00Z",
			}
			topics["topic-ws-1"] = rec
			send(rec)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/custom-topics"):
			items := make([]map[string]any, 0, len(topics))
			for _, rec := range topics {
				items = append(items, rec)
			}
			send(map[string]any{"custom_topics": items, "next_offset": 0})
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/custom-topics/"):
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			rec := topics["topic-ws-1"]
			if n, ok := b["topic_name"]; ok {
				rec["topic_name"] = n
			}
			if d, ok := b["description"]; ok {
				rec["description"] = d
			}
			rec["last_modified_ts"] = "2026-10-04T00:00:00Z"
			send(rec)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/custom-topics/"):
			delete(topics, "topic-ws-1")
			send(map[string]any{"message": "deleted"})
		default:
			t.Errorf("unexpected runtime route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	base := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  runtime {
    mgmt_endpoint = %q
  }
}
`, srv.URL+"/token", srv.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Creating a new custom topic without workspace_id must fail at plan time.
				Config: base + `
resource "prisma-airs_runtime_custom_topic" "unscoped" {
  topic_name  = "finance"
  description = "desc"
}
`,
				ExpectError: regexp.MustCompile(`workspace_id is required`),
			},
			{
				// Workspace-scoped create must send exact x-workspace-id header.
				Config: base + fmt.Sprintf(`
resource "prisma-airs_runtime_custom_topic" "scoped" {
  workspace_id = %q
  topic_name   = "finance"
  description  = "desc"
}
`, wsUUID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_runtime_custom_topic.scoped", "workspace_id", wsUUID),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						for _, h := range seenHeaders {
							if !strings.Contains(h, "ws="+wsUUID) {
								return fmt.Errorf("expected all runtime requests to carry x-workspace-id=%s, saw %v", wsUUID, seenHeaders)
							}
						}
						if len(seenHeaders) == 0 {
							return fmt.Errorf("no runtime requests recorded")
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "prisma-airs_runtime_custom_topic.scoped",
				ImportState:       true,
				ImportStateId:     wsUUID + "/topic-ws-1",
				ImportStateVerify: true,
			},
		},
	})
}

func TestRedTeamWorkspaceScopingCreateGateAndScopeErrors(t *testing.T) {
	const wsUUID = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"
	var mu sync.Mutex
	var seenHeaders []string
	promptSets := map[string]map[string]any{}
	failMissingAccess := false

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
		if failMissingAccess {
			w.WriteHeader(http.StatusForbidden)
			send(map[string]any{"code": "missing_scope_access", "workspace_id": wsUUID, "message": "raw secret detail should never leak"})
			return
		}
		ws := r.Header.Get("x-workspace-id")
		seenHeaders = append(seenHeaders, fmt.Sprintf("%s %s ws=%s", r.Method, r.URL.Path, ws))

		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/custom-attack/prompt-sets"):
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			rec := map[string]any{
				"uuid":        "ps-ws-1",
				"name":        b["name"],
				"description": b["description"],
				"status":      "ACTIVE",
				"active":      true,
				"archive":     false,
				"created_at":  "2026-10-03T00:00:00Z",
				"updated_at":  "2026-10-03T00:00:00Z",
			}
			promptSets["ps-ws-1"] = rec
			send(rec)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/custom-attack/prompt-sets/ps-ws-1"):
			rec, ok := promptSets["ps-ws-1"]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				send(map[string]any{"message": "not found"})
				return
			}
			send(rec)
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/custom-attack/prompt-sets/ps-ws-1/archive"):
			if rec, ok := promptSets["ps-ws-1"]; ok {
				rec["archive"] = true
			}
			send(map[string]any{"status": "archived"})
		default:
			t.Errorf("unexpected redteam route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	base := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  red_team {
    data_endpoint = %q
    mgmt_endpoint = %q
  }
}
`, srv.URL+"/token", srv.URL, srv.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: base + `
resource "prisma-airs_red_team_custom_prompt_set" "unscoped" {
  name = "prompts"
}
`,
				ExpectError: regexp.MustCompile(`workspace_id is required`),
			},
			{
				PreConfig: func() {
					mu.Lock()
					failMissingAccess = true
					mu.Unlock()
				},
				Config: base + fmt.Sprintf(`
resource "prisma-airs_red_team_custom_prompt_set" "scoped" {
  workspace_id = %q
  name         = "prompts"
}
`, wsUUID),
				ExpectError: regexp.MustCompile(`missing_scope_access`),
			},
			{
				PreConfig: func() {
					mu.Lock()
					failMissingAccess = false
					mu.Unlock()
				},
				Config: base + fmt.Sprintf(`
resource "prisma-airs_red_team_custom_prompt_set" "scoped" {
  workspace_id = %q
  name         = "prompts"
}
`, wsUUID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_red_team_custom_prompt_set.scoped", "workspace_id", wsUUID),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						for _, h := range seenHeaders {
							if !strings.Contains(h, "ws="+wsUUID) {
								return fmt.Errorf("expected all red team requests to carry x-workspace-id=%s, saw %v", wsUUID, seenHeaders)
							}
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "prisma-airs_red_team_custom_prompt_set.scoped",
				ImportState:       true,
				ImportStateId:     wsUUID + "/ps-ws-1",
				ImportStateVerify: true,
			},
		},
	})
}

func TestGatewayControlPlaneInjectsWorkspaceQueryParam(t *testing.T) {
	const wsUUID = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"
	var mu sync.Mutex
	var queryLog []string
	active := false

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
		queryLog = append(queryLog, fmt.Sprintf("%s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery))
		switch {
		case r.URL.Path == "/data/configs" && r.Method == http.MethodPost:
			active = true
			send(map[string]any{"id": "cfg-1", "slug": "cfg-slug", "version_id": "ver-1"})
		case r.URL.Path == "/data/configs/cfg-1" && r.Method == http.MethodGet:
			if !active {
				w.WriteHeader(http.StatusNotFound)
				send(map[string]any{"message": "not found"})
				return
			}
			send(map[string]any{
				"id":              "cfg-1",
				"slug":            "cfg-slug",
				"name":            "routing",
				"workspace_id":    wsUUID,
				"status":          "active",
				"version_id":      "ver-1",
				"created_at":      "2026-10-03T00:00:00Z",
				"last_updated_at": "2026-10-03T00:00:00Z",
				"config":          map[string]any{"provider": "openai"},
			})
		case r.URL.Path == "/data/configs/cfg-1" && r.Method == http.MethodPut:
			send(map[string]any{"id": "cfg-1", "version_id": "ver-2"})
		case r.URL.Path == "/data/configs/cfg-1" && r.Method == http.MethodDelete:
			active = false
			send(map[string]any{})
		default:
			t.Errorf("unexpected gateway route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  gateway {
    data_endpoint  = %q
    admin_endpoint = %q
  }
}

resource "prisma-airs_gateway_config" "c" {
  name         = "routing"
  workspace_id = %q
  config = {
    provider = "openai"
  }
}
`, srv.URL+"/token", srv.URL+"/data", srv.URL+"/admin", wsUUID)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg,
				Check: func(*terraform.State) error {
					mu.Lock()
					defer mu.Unlock()
					for _, q := range queryLog {
						if !strings.Contains(q, "workspace_id="+wsUUID) {
							return fmt.Errorf("expected Gateway Config request to inject ?workspace_id=%s, got %v", wsUUID, queryLog)
						}
					}
					if len(queryLog) < 2 {
						return fmt.Errorf("expected POST and GET with workspace_id, got %v", queryLog)
					}
					return nil
				},
			},
			{
				ResourceName:      "prisma-airs_gateway_config.c",
				ImportState:       true,
				ImportStateId:     wsUUID + "/cfg-1",
				ImportStateVerify: true,
			},
		},
	})
}
