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

func TestSupplyChainModelSecurityGroupMoveResourceStateProtocol(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(provider.New("test")())()
	schemas, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if schemas.ResourceSchemas["prisma-airs_supply_chain_model_security_group"] == nil {
		t.Fatal("missing prisma-airs_supply_chain_model_security_group resource schema")
	}

	raw := `{"id":"550e8400-e29b-41d4-a716-446655440000","uuid":"550e8400-e29b-41d4-a716-446655440000","name":"prod-models","description":"HF models","source_type":"HUGGING_FACE","state":"ACTIVE","created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-04T00:00:00Z"}`
	resp, err := server.MoveResourceState(ctx, &tfprotov6.MoveResourceStateRequest{
		SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs",
		SourceTypeName:        "prisma-airs_supply_chain_security_group",
		SourceSchemaVersion:   0,
		SourceState:           &tfprotov6.RawState{JSON: []byte(raw)},
		TargetTypeName:        "prisma-airs_supply_chain_model_security_group",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError || d.Severity == tfprotov6.DiagnosticSeverityWarning {
			t.Fatalf("unexpected MoveResourceState diagnostic: %s: %s", d.Summary, d.Detail)
		}
	}
	val, err := resp.TargetState.Unmarshal(schemas.ResourceSchemas["prisma-airs_supply_chain_model_security_group"].ValueType())
	if err != nil {
		t.Fatalf("unmarshal moved state: %v", err)
	}
	var attrs map[string]tftypes.Value
	if err := val.As(&attrs); err != nil {
		t.Fatal(err)
	}
	var gotName, gotUUID, gotSource string
	_ = attrs["name"].As(&gotName)
	_ = attrs["uuid"].As(&gotUUID)
	_ = attrs["source_type"].As(&gotSource)
	if gotUUID != "550e8400-e29b-41d4-a716-446655440000" || gotName != "prod-models" || gotSource != "HUGGING_FACE" {
		t.Fatalf("unexpected moved attributes: uuid=%q name=%q source=%q", gotUUID, gotName, gotSource)
	}
}

func TestSupplyChainModelSecurityGroupMovedBlockCLI(t *testing.T) {
	const groupUUID = "550e8400-e29b-41d4-a716-446655440000"
	var mu sync.Mutex
	creates, deletes := 0, 0
	tombstoned := false
	name := "ml-models"
	desc := "HF models"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		groupJSON := func() map[string]any {
			return map[string]any{
				"uuid":         groupUUID,
				"tsg_id":       "123",
				"name":         name,
				"description":  desc,
				"source_type":  "HUGGING_FACE",
				"state":        "ACTIVE",
				"is_tombstone": tombstoned,
				"created_at":   "2026-10-03T00:00:00Z",
				"updated_at":   "2026-10-03T00:00:00Z",
			}
		}
		switch {
		case r.URL.Path == "/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 3600})
		case r.Method == http.MethodPost && r.URL.Path == "/mgmt/v1/security-groups":
			creates++
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			name, _ = b["name"].(string)
			desc, _ = b["description"].(string)
			tombstoned = false
			_ = json.NewEncoder(w).Encode(groupJSON())
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/security-groups/"+groupUUID:
			_ = json.NewEncoder(w).Encode(groupJSON())
		case r.Method == http.MethodPut && r.URL.Path == "/mgmt/v1/security-groups/"+groupUUID:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			if v, ok := b["name"].(string); ok {
				name = v
			}
			if v, ok := b["description"].(string); ok {
				desc = v
			}
			_ = json.NewEncoder(w).Encode(groupJSON())
		case r.Method == http.MethodDelete && r.URL.Path == "/mgmt/v1/security-groups/"+groupUUID:
			deletes++
			tombstoned = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	providerCfg := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  supply_chain {
    data_endpoint = %q
    mgmt_endpoint = %q
  }
}
`, srv.URL+"/token", srv.URL+"/data", srv.URL+"/mgmt")

	step1Legacy := providerCfg + `
resource "prisma-airs_supply_chain_security_group" "models" {
  name        = "ml-models"
  description = "HF models"
  source_type = "HUGGING_FACE"
}
`
	step2Moved := providerCfg + `
moved {
  from = prisma-airs_supply_chain_security_group.models
  to   = prisma-airs_supply_chain_model_security_group.models
}

resource "prisma-airs_supply_chain_model_security_group" "models" {
  name        = "ml-models"
  description = "HF models"
  source_type = "HUGGING_FACE"
}
`
	step3Update := providerCfg + `
resource "prisma-airs_supply_chain_model_security_group" "models" {
  name        = "ml-models-renamed"
  description = "Updated description"
  source_type = "HUGGING_FACE"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1Legacy,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_security_group.models", "uuid", groupUUID),
				),
			},
			{
				Config: step2Moved,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_model_security_group.models", "uuid", groupUUID),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_model_security_group.models", "name", "ml-models"),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						if creates != 1 || deletes != 0 {
							return fmt.Errorf("moved {} must not recreate or delete group: creates=%d deletes=%d", creates, deletes)
						}
						return nil
					},
				),
			},
			{
				Config:   step2Moved,
				PlanOnly: true,
			},
			{
				Config: step3Update,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_model_security_group.models", "name", "ml-models-renamed"),
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if !tombstoned || deletes != 1 {
				return fmt.Errorf("expected destroy tombstone: tombstoned=%v deletes=%d", tombstoned, deletes)
			}
			return nil
		},
	})
}

func TestSupplyChainUnifiedGroupsRulesOverridesAndDataSourcesCLI(t *testing.T) {
	const scsgUUID = "550e8400-e29b-41d4-a716-446655440000"
	const modelChildHF = "11111111-1111-4111-8111-111111111111"
	const modelChildS3 = "22222222-2222-4222-8222-222222222222"
	const skillChild = "33333333-3333-4333-8333-333333333333"
	const riUUID = "660e8400-e29b-41d4-a716-446655440000"
	const ruleUUID = "880e8400-e29b-41d4-a716-446655440000"
	const ovUUID1 = "990e8400-e29b-41d4-a716-446655440001"
	const ovUUID2 = "990e8400-e29b-41d4-a716-446655440002"
	const artUUID = "bb0e8400-e29b-41d4-a716-446655440000"
	const scanUUID = "cc0e8400-e29b-41d4-a716-446655440000"
	fp := strings.Repeat("c", 64)

	var mu sync.Mutex
	scsgActive := false
	scsgTombstoned := false
	scsgName := ""
	scsgDesc := ""
	modelChildren := []map[string]any{}
	skillChildren := []map[string]any{}

	riState := "ALLOWING"
	riFields := map[string]any{}

	ovCreates := 0
	overrides := map[string]map[string]any{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		scsgJSON := func() map[string]any {
			return map[string]any{
				"uuid":                  scsgUUID,
				"tsg_id":                "123",
				"name":                  scsgName,
				"description":           scsgDesc,
				"state":                 "ACTIVE",
				"is_tombstone":          scsgTombstoned,
				"version":               1,
				"created_at":            "2026-12-17T00:00:00Z",
				"updated_at":            "2026-12-17T00:00:00Z",
				"model_security_groups": modelChildren,
				"skill_security_groups": skillChildren,
			}
		}
		riJSON := func() map[string]any {
			out := map[string]any{
				"uuid":                riUUID,
				"tsg_id":              "123",
				"artifact_type":       "MODEL",
				"security_group_uuid": modelChildHF,
				"security_rule_uuid":  ruleUUID,
				"state":               riState,
				"created_at":          "2026-12-17T00:00:00Z",
				"updated_at":          "2026-12-17T00:00:00Z",
				"rule": map[string]any{
					"uuid":               ruleUUID,
					"name":               "Approved Model Formats",
					"description":        "Allow listed formats",
					"rule_type":          "ARTIFACT",
					"compatible_sources": []string{"HUGGING_FACE", "S3"},
					"default_state":      "ALLOWING",
				},
			}
			if len(riFields) > 0 {
				out["field_values"] = riFields
			}
			return out
		}

		switch {
		case r.URL.Path == "/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 3600})
		case r.Method == http.MethodPost && r.URL.Path == "/mgmt/v1/supply-chain-security-groups":
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			scsgActive = true
			scsgTombstoned = false
			scsgName, _ = b["name"].(string)
			scsgDesc, _ = b["description"].(string)
			modelChildren = []map[string]any{}
			if ms, ok := b["model_security_groups"].([]any); ok {
				for _, item := range ms {
					m := item.(map[string]any)
					id := modelChildHF
					if m["source_type"] == "S3" {
						id = modelChildS3
					}
					modelChildren = append(modelChildren, map[string]any{
						"artifact_sg_uuid": id, "artifact_type": "MODEL", "source_type": m["source_type"], "state": "ACTIVE", "enabled_rule_count": 5, "version": 1,
					})
				}
			}
			skillChildren = []map[string]any{}
			if ss, ok := b["skill_security_groups"].([]any); ok && len(ss) > 0 {
				skillChildren = append(skillChildren, map[string]any{
					"artifact_sg_uuid": skillChild, "artifact_type": "SKILL", "source_type": "LOCAL", "state": "ACTIVE", "enabled_rule_count": 3, "version": 1,
				})
			}
			_ = json.NewEncoder(w).Encode(scsgJSON())
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/supply-chain-security-groups":
			rows := []map[string]any{}
			if scsgActive && !scsgTombstoned {
				rows = append(rows, map[string]any{
					"uuid": scsgUUID, "tsg_id": "123", "name": scsgName, "description": scsgDesc, "state": "ACTIVE",
					"is_tombstone": false, "version": 1, "artifact_sg_count": len(modelChildren) + len(skillChildren),
					"model_source_types": []string{"HUGGING_FACE"}, "created_at": "2026-12-17T00:00:00Z", "updated_at": "2026-12-17T00:00:00Z",
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"supply_chain_security_groups": rows, "pagination": map[string]any{"total_items": len(rows)}})
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID:
			_ = json.NewEncoder(w).Encode(scsgJSON())
		case r.Method == http.MethodPatch && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			if v, ok := b["name"].(string); ok {
				scsgName = v
			}
			if v, ok := b["description"].(string); ok {
				scsgDesc = v
			}
			if ops, ok := b["operations"].([]any); ok {
				for _, raw := range ops {
					op := raw.(map[string]any)
					if op["operation"] == "CREATE" {
						payload := op["payload"].(map[string]any)
						if op["artifact_type"] == "MODEL" {
							modelChildren = append(modelChildren, map[string]any{
								"artifact_sg_uuid": modelChildS3, "artifact_type": "MODEL", "source_type": payload["source_type"], "state": "ACTIVE", "enabled_rule_count": 4, "version": 1,
							})
						}
					} else if op["operation"] == "DELETE" {
						uid, _ := op["artifact_sg_uuid"].(string)
						if op["artifact_type"] == "MODEL" {
							kept := []map[string]any{}
							for _, c := range modelChildren {
								if c["artifact_sg_uuid"] != uid {
									kept = append(kept, c)
								}
							}
							modelChildren = kept
						} else if op["artifact_type"] == "SKILL" {
							skillChildren = []map[string]any{}
						}
					}
				}
			}
			_ = json.NewEncoder(w).Encode(scsgJSON())
		case r.Method == http.MethodDelete && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID:
			scsgTombstoned = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID+"/rule-instances/"+riUUID:
			_ = json.NewEncoder(w).Encode(riJSON())
		case r.Method == http.MethodPatch && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID+"/rule-instances":
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			item := b["rule_instances"].(map[string]any)[riUUID].(map[string]any)
			if v, ok := item["state"].(string); ok {
				riState = v
			}
			if fv, exists := item["field_values"]; exists {
				if fv == nil {
					riFields = map[string]any{}
				} else {
					riFields = fv.(map[string]any)
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"rule_instances": []any{riJSON()}})
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/security-rules":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"rules": []map[string]any{
					{"uuid": ruleUUID, "name": "Skill Prompt Guard", "description": "Blocks injected skill prompts", "rule_type": "ARTIFACT", "artifact_type": "SKILL", "default_state": "BLOCKING", "compatible_sources": []string{"LOCAL"}},
				},
				"pagination": map[string]any{"total_items": 1},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/mgmt/v1/artifact-overrides":
			ovCreates++
			id := ovUUID1
			if ovCreates > 1 {
				id = ovUUID2
			}
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			rec := map[string]any{
				"uuid": id, "tsg_id": "123", "artifact_name": b["artifact_name"], "artifact_type": b["artifact_type"],
				"fingerprint": b["fingerprint"], "decision": b["decision"], "trusted_by": b["trusted_by"],
				"reason": b["reason"], "original_scan_uuid": b["original_scan_uuid"],
				"created_by": "svc@example.com", "version": 1, "created_at": "2026-12-17T00:00:00Z", "updated_at": "2026-12-17T00:00:00Z",
			}
			overrides[id] = rec
			_ = json.NewEncoder(w).Encode(rec)
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/artifact-overrides":
			rows := make([]map[string]any, 0, len(overrides))
			for _, rec := range overrides {
				rows = append(rows, rec)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"artifact_overrides": rows, "pagination": map[string]any{"total_items": len(rows)}})
		case strings.HasPrefix(r.URL.Path, "/mgmt/v1/artifact-overrides/"):
			id := strings.TrimPrefix(r.URL.Path, "/mgmt/v1/artifact-overrides/")
			rec, ok := overrides[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"not found"}`))
				return
			}
			if r.Method == http.MethodDelete {
				delete(overrides, id)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			_ = json.NewEncoder(w).Encode(rec)
		case r.Method == http.MethodGet && r.URL.Path == "/data/v1/artifacts":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"artifacts": []map[string]any{
					{"uuid": artUUID, "tsg_id": "123", "name": "coding-skill", "created_at": "2026-12-17T00:00:00Z", "updated_at": "2026-12-17T00:00:00Z", "latest_version_outcome": "ALLOWED"},
				},
				"count_capped": false,
				"pagination":   map[string]any{"total_items": 1},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/data/v1/artifact-scans":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"scans": []map[string]any{
					{"uuid": scanUUID, "tsg_id": "123", "name": "ci-skill-scan", "status": "COMPLETED", "source_type": "LOCAL", "channel": "CI_CD", "artifact_type": "SKILL", "eval_outcome": "ALLOWED", "created_at": "2026-12-17T00:00:00Z", "updated_at": "2026-12-17T00:00:00Z"},
				},
				"count_capped": false,
				"pagination":   map[string]any{"total_items": 1},
			})
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	base := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  supply_chain {
    data_endpoint = %q
    mgmt_endpoint = %q
  }
}
`, srv.URL+"/token", srv.URL+"/data", srv.URL+"/mgmt")

	step1 := base + fmt.Sprintf(`
resource "prisma-airs_supply_chain_group" "prod" {
  name        = "prod-supply-chain"
  description = "Models and agent skills"

  model_security_group {
    source_type = "HUGGING_FACE"
  }

  skill_security_group {}
}

resource "prisma-airs_supply_chain_group_rule" "formats" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.prod.uuid
  rule_instance_uuid      = %q
  state                   = "BLOCKING"
  field_values = {
    approved_formats = ["safetensors"]
  }
}

resource "prisma-airs_supply_chain_artifact_override" "trusted" {
  artifact_name = "internal-coding-skill"
  fingerprint   = %q
  trusted_by    = "secops@example.com"
  reason        = "Signed internal release"
}

data "prisma-airs_supply_chain_groups" "all" {
  depends_on = [prisma-airs_supply_chain_group.prod]
}

data "prisma-airs_supply_chain_security_rules" "skill" {
  artifact_type = "SKILL"
}

data "prisma-airs_supply_chain_artifact_overrides" "all" {
  artifact_type = "SKILL"
  depends_on    = [prisma-airs_supply_chain_artifact_override.trusted]
}

data "prisma-airs_supply_chain_artifacts" "skills" {
  artifact_type = "SKILL"
}

data "prisma-airs_supply_chain_artifact_scans" "recent" {
  statuses       = ["COMPLETED"]
  artifact_types = ["SKILL"]
}
`, riUUID, fp)

	step2UpdateAndReplaceOverride := base + fmt.Sprintf(`
resource "prisma-airs_supply_chain_group" "prod" {
  name        = "prod-supply-chain-v2"
  description = "Models only"

  model_security_group {
    source_type = "S3"
  }
}

resource "prisma-airs_supply_chain_group_rule" "formats" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.prod.uuid
  rule_instance_uuid      = %q
  state                   = "DISABLED"
}

resource "prisma-airs_supply_chain_artifact_override" "trusted" {
  artifact_name = "internal-coding-skill"
  fingerprint   = %q
  trusted_by    = "secops@example.com"
  reason        = "Renewed approval"
}
`, riUUID, fp)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group.prod", "uuid", scsgUUID),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group.prod", "artifact_security_groups.#", "2"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group_rule.formats", "original_state", "ALLOWING"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group_rule.formats", "state", "BLOCKING"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_artifact_override.trusted", "uuid", ovUUID1),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_artifact_override.trusted", "artifact_type", "SKILL"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_artifact_override.trusted", "decision", "ALLOW"),
					resource.TestCheckResourceAttr("data.prisma-airs_supply_chain_groups.all", "total_count", "1"),
					resource.TestCheckResourceAttr("data.prisma-airs_supply_chain_security_rules.skill", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.prisma-airs_supply_chain_artifact_overrides.all", "total_count", "1"),
					resource.TestCheckResourceAttr("data.prisma-airs_supply_chain_artifacts.skills", "total_count", "1"),
					resource.TestCheckResourceAttr("data.prisma-airs_supply_chain_artifact_scans.recent", "total_count", "1"),
				),
			},
			{
				Config:   step1,
				PlanOnly: true,
			},
			{
				Config: step2UpdateAndReplaceOverride,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group.prod", "name", "prod-supply-chain-v2"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group.prod", "artifact_security_groups.#", "1"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group_rule.formats", "state", "DISABLED"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_group_rule.formats", "original_state", "ALLOWING"),
					resource.TestCheckResourceAttr("prisma-airs_supply_chain_artifact_override.trusted", "uuid", ovUUID2),
				),
			},
			{
				Config:   step2UpdateAndReplaceOverride,
				PlanOnly: true,
			},
		},
		CheckDestroy: func(*terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if !scsgTombstoned {
				return fmt.Errorf("expected SCSG to be tombstoned on destroy")
			}
			if riState != "ALLOWING" {
				return fmt.Errorf("expected group rule state restored to ALLOWING on destroy, got %q", riState)
			}
			if len(overrides) != 0 {
				return fmt.Errorf("expected all artifact overrides deleted, %d remain", len(overrides))
			}
			return nil
		},
	})
}
