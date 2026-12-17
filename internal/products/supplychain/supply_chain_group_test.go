package supplychain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newTestModelSecProviderData(t *testing.T, handler http.HandlerFunc) product.Data {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			_, _ = w.Write([]byte(`{"access_token":"fixture-tok","expires_in":3600}`))
			return
		}
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	client, err := modelsecurity.NewClient(modelsecurity.Opts{
		ClientID:                "id",
		ClientSecret:            "secret",
		TsgID:                   "123",
		TokenEndpoint:           srv.URL + "/token",
		DataEndpoint:            srv.URL + "/data",
		MgmtEndpoint:            srv.URL + "/mgmt",
		WithoutResponseDefaults: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return product.Data{"supply_chain": &Clients{Models: client, TenantID: "123"}}
}

func TestSupplyChainGroupValidateAndCRUD(t *testing.T) {
	ctx := context.Background()
	const scsgUUID = "550e8400-e29b-41d4-a716-446655440000"
	const modelChildHF = "11111111-1111-4111-8111-111111111111"
	const modelChildS3 = "22222222-2222-4222-8222-222222222222"
	const skillChild = "33333333-3333-4333-8333-333333333333"

	var mu sync.Mutex
	var lastPatchOps []map[string]any
	tombstoned := false
	currentName := "prod-scsg"
	currentDesc := "initial"
	modelChildren := []map[string]any{}
	skillChildren := []map[string]any{}
	failNextCreateWithSecret := false

	pdata := newTestModelSecProviderData(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		respPayload := func() map[string]any {
			return map[string]any{
				"uuid":                  scsgUUID,
				"tsg_id":                "123",
				"name":                  currentName,
				"description":           currentDesc,
				"state":                 "ACTIVE",
				"is_tombstone":          tombstoned,
				"version":               1,
				"created_at":            "2026-12-17T00:00:00Z",
				"updated_at":            "2026-12-17T00:00:00Z",
				"model_security_groups": modelChildren,
				"skill_security_groups": skillChildren,
			}
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/mgmt/v1/supply-chain-security-groups":
			if failNextCreateWithSecret {
				failNextCreateWithSecret = false
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"LEAKY_INTERNAL_TOKEN_ABC999"}`))
				return
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			currentName, _ = body["name"].(string)
			currentDesc, _ = body["description"].(string)
			modelChildren = []map[string]any{}
			if ms, ok := body["model_security_groups"].([]any); ok {
				for _, item := range ms {
					m := item.(map[string]any)
					id := modelChildHF
					if m["source_type"] == "S3" {
						id = modelChildS3
					}
					modelChildren = append(modelChildren, map[string]any{
						"artifact_sg_uuid":   id,
						"artifact_type":      "MODEL",
						"source_type":        m["source_type"],
						"state":              "ACTIVE",
						"enabled_rule_count": 5,
						"version":            1,
					})
				}
			}
			skillChildren = []map[string]any{}
			if ss, ok := body["skill_security_groups"].([]any); ok && len(ss) > 0 {
				skillChildren = append(skillChildren, map[string]any{
					"artifact_sg_uuid":   skillChild,
					"artifact_type":      "SKILL",
					"source_type":        "LOCAL",
					"state":              "ACTIVE",
					"enabled_rule_count": 3,
					"version":            1,
				})
			}
			_ = json.NewEncoder(w).Encode(respPayload())
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID:
			_ = json.NewEncoder(w).Encode(respPayload())
		case r.Method == http.MethodPatch && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if v, ok := body["name"].(string); ok {
				currentName = v
			}
			if v, ok := body["description"].(string); ok {
				currentDesc = v
			}
			lastPatchOps = nil
			if ops, ok := body["operations"].([]any); ok {
				for _, raw := range ops {
					op := raw.(map[string]any)
					lastPatchOps = append(lastPatchOps, op)
					switch op["operation"] {
					case "CREATE":
						payload := op["payload"].(map[string]any)
						switch op["artifact_type"] {
						case "MODEL":
							modelChildren = append(modelChildren, map[string]any{
								"artifact_sg_uuid":   modelChildS3,
								"artifact_type":      "MODEL",
								"source_type":        payload["source_type"],
								"state":              "ACTIVE",
								"enabled_rule_count": 4,
								"version":            1,
							})
						case "SKILL":
							skillChildren = append(skillChildren, map[string]any{
								"artifact_sg_uuid":   skillChild,
								"artifact_type":      "SKILL",
								"source_type":        "LOCAL",
								"state":              "ACTIVE",
								"enabled_rule_count": 3,
								"version":            1,
							})
						}
					case "DELETE":
						targetUUID, _ := op["artifact_sg_uuid"].(string)
						switch op["artifact_type"] {
						case "MODEL":
							kept := []map[string]any{}
							for _, c := range modelChildren {
								if c["artifact_sg_uuid"] != targetUUID {
									kept = append(kept, c)
								}
							}
							modelChildren = kept
						case "SKILL":
							skillChildren = []map[string]any{}
						}
					}
				}
			}
			_ = json.NewEncoder(w).Encode(respPayload())
		case r.Method == http.MethodDelete && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID:
			tombstoned = true
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	})

	res := NewSupplyChainGroupResource()
	var sr resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &sr)
	var cr resource.ConfigureResponse
	res.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: pdata}, &cr)
	if cr.Diagnostics.HasError() {
		t.Fatal(cr.Diagnostics)
	}

	// ValidateConfig must reject empty children.
	emptyModel := SupplyChainGroupResourceModel{
		Name:                   types.StringValue("empty"),
		Description:            types.StringValue(""),
		ArtifactSecurityGroups: types.ListNull(artifactChildObjectType()),
		ModelSecurityGroup:     []SupplyChainModelChildInput{},
		SkillSecurityGroup:     []SupplyChainSkillChildInput{},
	}
	emptyState := tfsdk.State{Schema: sr.Schema}
	if d := emptyState.Set(ctx, emptyModel); d.HasError() {
		t.Fatal(d)
	}
	var vr resource.ValidateConfigResponse
	res.(resource.ResourceWithValidateConfig).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: emptyState.Raw}}, &vr)
	if !vr.Diagnostics.HasError() {
		t.Fatal("ValidateConfig must reject supply_chain_group with neither model_security_group nor skill_security_group")
	}

	// Error redaction check on upstream 500.
	failNextCreateWithSecret = true
	planModel := SupplyChainGroupResourceModel{
		Name:                   types.StringValue("prod-scsg"),
		Description:            types.StringValue("initial"),
		ArtifactSecurityGroups: types.ListUnknown(artifactChildObjectType()),
		ModelSecurityGroup: []SupplyChainModelChildInput{
			{SourceType: types.StringValue("HUGGING_FACE")},
		},
		SkillSecurityGroup: []SupplyChainSkillChildInput{
			{SourceType: types.StringValue("LOCAL")},
		},
	}
	plan := tfsdk.Plan{Schema: sr.Schema}
	if d := plan.Set(ctx, planModel); d.HasError() {
		t.Fatal(d)
	}
	errCreate := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: plan}, &errCreate)
	if !errCreate.Diagnostics.HasError() {
		t.Fatal("expected error on 500")
	}
	for _, d := range errCreate.Diagnostics.Errors() {
		if strings.Contains(d.Detail(), "LEAKY_INTERNAL_TOKEN_ABC999") {
			t.Fatalf("diagnostic leaked upstream body: %s", d.Detail())
		}
	}

	// Successful Create.
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics)
	}
	var created SupplyChainGroupResourceModel
	if d := createResp.State.Get(ctx, &created); d.HasError() {
		t.Fatal(d)
	}
	if created.UUID.ValueString() != scsgUUID || len(created.ArtifactSecurityGroups.Elements()) != 2 {
		t.Fatalf("unexpected created state: %+v", created)
	}

	// Update: swap MODEL HUGGING_FACE -> S3 and drop SKILL child; verify CREATE precedes DELETE.
	updatePlanModel := created
	updatePlanModel.Name = types.StringValue("prod-scsg-v2")
	updatePlanModel.Description = types.StringValue("")
	updatePlanModel.ModelSecurityGroup = []SupplyChainModelChildInput{
		{SourceType: types.StringValue("S3")},
	}
	updatePlanModel.SkillSecurityGroup = nil
	updatePlan := tfsdk.Plan{Schema: sr.Schema}
	if d := updatePlan.Set(ctx, updatePlanModel); d.HasError() {
		t.Fatal(d)
	}
	updateResp := resource.UpdateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Update(ctx, resource.UpdateRequest{Plan: updatePlan, State: createResp.State}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update failed: %v", updateResp.Diagnostics)
	}
	if len(lastPatchOps) != 3 {
		t.Fatalf("expected 3 PATCH operations (CREATE S3, DELETE HF, DELETE SKILL), got %+v", lastPatchOps)
	}
	if lastPatchOps[0]["operation"] != "CREATE" {
		t.Fatalf("CREATE must precede DELETE to avoid transient empty SCSG, got %+v", lastPatchOps)
	}

	// Delete must verify tombstone.
	delResp := resource.DeleteResponse{State: updateResp.State}
	res.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", delResp.Diagnostics)
	}

	// Read on tombstoned resource removes state.
	readResp := resource.ReadResponse{State: updateResp.State}
	res.Read(ctx, resource.ReadRequest{State: updateResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("expected tombstoned SCSG to be removed from state on Read")
	}

	// Import on tombstoned resource must fail.
	impResp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.(resource.ResourceWithImportState).ImportState(ctx, resource.ImportStateRequest{ID: scsgUUID}, &impResp)
	if !impResp.Diagnostics.HasError() {
		t.Fatal("expected error importing tombstoned SCSG")
	}
}

func TestSupplyChainGroupRuleLifecycleAndRestoration(t *testing.T) {
	ctx := context.Background()
	const scsgUUID = "550e8400-e29b-41d4-a716-446655440000"
	const riUUID = "660e8400-e29b-41d4-a716-446655440000"
	const sgUUID = "770e8400-e29b-41d4-a716-446655440000"
	const ruleUUID = "880e8400-e29b-41d4-a716-446655440000"

	var mu sync.Mutex
	curState := "ALLOWING"
	curFields := map[string]any{}
	patchCount := 0

	pdata := newTestModelSecProviderData(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		riJSON := func() map[string]any {
			out := map[string]any{
				"uuid":                riUUID,
				"tsg_id":              "123",
				"artifact_type":       "MODEL",
				"security_group_uuid": sgUUID,
				"security_rule_uuid":  ruleUUID,
				"state":               curState,
				"created_at":          "2026-12-17T00:00:00Z",
				"updated_at":          "2026-12-17T00:00:00Z",
				"rule": map[string]any{
					"uuid":               ruleUUID,
					"name":               "Approved Model Formats",
					"description":        "Allow listed formats",
					"rule_type":          "ARTIFACT",
					"compatible_sources": []string{"LOCAL"},
					"default_state":      "ALLOWING",
				},
			}
			if len(curFields) > 0 {
				out["field_values"] = curFields
			}
			return out
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID+"/rule-instances/"+riUUID:
			_ = json.NewEncoder(w).Encode(riJSON())
		case r.Method == http.MethodPatch && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID+"/rule-instances":
			patchCount++
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			ris := body["rule_instances"].(map[string]any)
			item := ris[riUUID].(map[string]any)
			if st, ok := item["state"].(string); ok {
				curState = st
			}
			if fv, exists := item["field_values"]; exists {
				if fv == nil {
					curFields = map[string]any{}
				} else {
					curFields = fv.(map[string]any)
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"rule_instances": []any{riJSON()}})
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	})

	res := NewSupplyChainGroupRuleResource()
	var sr resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &sr)
	var cr resource.ConfigureResponse
	res.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: pdata}, &cr)
	if cr.Diagnostics.HasError() {
		t.Fatal(cr.Diagnostics)
	}

	fvMap, diags := types.MapValueFrom(ctx, types.ListType{ElemType: types.StringType}, map[string][]string{
		"approved_formats": {"safetensors"},
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	planModel := SupplyChainGroupRuleResourceModel{
		SupplyChainGroupUUID: types.StringValue(scsgUUID),
		RuleInstanceUUID:     types.StringValue(riUUID),
		State:                types.StringValue("BLOCKING"),
		FieldValues:          fvMap,
	}
	plan := tfsdk.Plan{Schema: sr.Schema}
	if d := plan.Set(ctx, planModel); d.HasError() {
		t.Fatal(d)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics)
	}
	var created SupplyChainGroupRuleResourceModel
	if d := createResp.State.Get(ctx, &created); d.HasError() {
		t.Fatal(d)
	}
	if created.OriginalState.ValueString() != "ALLOWING" || created.State.ValueString() != "BLOCKING" || created.RuleName.ValueString() != "Approved Model Formats" {
		t.Fatalf("unexpected created group rule state: %+v", created)
	}

	// Delete restores original_state (ALLOWING).
	delResp := resource.DeleteResponse{State: createResp.State}
	res.Delete(ctx, resource.DeleteRequest{State: createResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", delResp.Diagnostics)
	}
	if curState != "ALLOWING" || patchCount != 2 {
		t.Fatalf("expected Delete to restore ALLOWING via PATCH: curState=%q patchCount=%d", curState, patchCount)
	}

	// Import by <group_uuid>/<rule_instance_uuid>.
	impResp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.(resource.ResourceWithImportState).ImportState(ctx, resource.ImportStateRequest{ID: scsgUUID + "/" + riUUID}, &impResp)
	if impResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", impResp.Diagnostics)
	}
	var imported SupplyChainGroupRuleResourceModel
	if d := impResp.State.Get(ctx, &imported); d.HasError() {
		t.Fatal(d)
	}
	if imported.OriginalState.ValueString() != "ALLOWING" || imported.ID.ValueString() != scsgUUID+"/"+riUUID {
		t.Fatalf("unexpected imported group rule: %+v", imported)
	}
}

func TestSupplyChainGroupsAndSecurityRulesDataSources(t *testing.T) {
	ctx := context.Background()
	const scsgUUID = "550e8400-e29b-41d4-a716-446655440000"
	const ruleUUID = "880e8400-e29b-41d4-a716-446655440000"

	var rulesQuery, groupsQuery string
	pdata := newTestModelSecProviderData(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mgmt/v1/supply-chain-security-groups":
			groupsQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"supply_chain_security_groups": []map[string]any{
					{
						"uuid":                     scsgUUID,
						"tsg_id":                   "123",
						"name":                     "prod-scsg",
						"description":              "Unified",
						"state":                    "ACTIVE",
						"is_tombstone":             false,
						"version":                  2,
						"artifact_sg_count":        2,
						"enabled_model_rule_count": 5,
						"total_model_rule_count":   10,
						"enabled_skill_rule_count": 3,
						"total_skill_rule_count":   6,
						"model_source_types":       []string{"HUGGING_FACE"},
						"created_at":               "2026-12-17T00:00:00Z",
						"updated_at":               "2026-12-17T00:00:00Z",
					},
				},
				"pagination": map[string]any{"total_items": 1},
			})
		case "/mgmt/v1/security-rules":
			rulesQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"rules": []map[string]any{
					{
						"uuid":               ruleUUID,
						"name":               "Prompt Injection in Skill",
						"description":        "Detects skill prompt injection",
						"rule_type":          "ARTIFACT",
						"artifact_type":      "SKILL",
						"default_state":      "BLOCKING",
						"compatible_sources": []string{"LOCAL"},
					},
				},
				"pagination": map[string]any{"total_items": 1},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Test data.prisma-airs_supply_chain_groups.
	gds := NewSupplyChainGroupsDataSource()
	var gsr datasource.SchemaResponse
	gds.Schema(ctx, datasource.SchemaRequest{}, &gsr)
	var gcr datasource.ConfigureResponse
	gds.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: pdata}, &gcr)
	if gcr.Diagnostics.HasError() {
		t.Fatal(gcr.Diagnostics)
	}
	gCfgModel := SupplyChainGroupsDataSourceModel{
		SearchQuery: types.StringValue("prod"),
		SortField:   types.StringValue("name"),
		SortDir:     types.StringValue("asc"),
		SourceTypes: types.ListNull(types.StringType),
	}
	gCfgState := tfsdk.State{Schema: gsr.Schema}
	if d := gCfgState.Set(ctx, gCfgModel); d.HasError() {
		t.Fatal(d)
	}
	grr := datasource.ReadResponse{State: tfsdk.State{Schema: gsr.Schema}}
	gds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: gsr.Schema, Raw: gCfgState.Raw}}, &grr)
	if grr.Diagnostics.HasError() {
		t.Fatalf("groups Read failed: %v", grr.Diagnostics)
	}
	if !strings.Contains(groupsQuery, "search_query=prod") || !strings.Contains(groupsQuery, "sort_field=name") {
		t.Fatalf("unexpected groups query: %q", groupsQuery)
	}

	// Test data.prisma-airs_supply_chain_security_rules with artifact_type + generation filters.
	rds := NewModelSecurityRulesDataSource()
	var rsr datasource.SchemaResponse
	rds.Schema(ctx, datasource.SchemaRequest{}, &rsr)
	var rcr datasource.ConfigureResponse
	rds.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: pdata}, &rcr)
	if rcr.Diagnostics.HasError() {
		t.Fatal(rcr.Diagnostics)
	}
	rCfgModel := ModelSecurityRulesDataSourceModel{
		ArtifactType: types.StringValue("SKILL"),
		Generation:   types.Int64Value(42),
		SourceType:   types.StringNull(),
		SearchQuery:  types.StringNull(),
	}
	rCfgState := tfsdk.State{Schema: rsr.Schema}
	if d := rCfgState.Set(ctx, rCfgModel); d.HasError() {
		t.Fatal(d)
	}
	rrr := datasource.ReadResponse{State: tfsdk.State{Schema: rsr.Schema}}
	rds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: rsr.Schema, Raw: rCfgState.Raw}}, &rrr)
	if rrr.Diagnostics.HasError() {
		t.Fatalf("security rules Read failed: %v", rrr.Diagnostics)
	}
	if !strings.Contains(rulesQuery, "artifact_type=SKILL") || !strings.Contains(rulesQuery, "generation=42") {
		t.Fatalf("unexpected rules query: %q", rulesQuery)
	}
	var rState ModelSecurityRulesDataSourceModel
	if d := rrr.State.Get(ctx, &rState); d.HasError() {
		t.Fatal(d)
	}
	if len(rState.Rules) != 1 || rState.Rules[0].ArtifactType.ValueString() != "SKILL" || rState.Rules[0].DefaultState.ValueString() != "BLOCKING" {
		t.Fatalf("unexpected rules state: %+v", rState.Rules)
	}
}

func TestSupplyChainGroupRuleInstancesDataSource(t *testing.T) {
	ctx := context.Background()
	const scsgUUID = "550e8400-e29b-41d4-a716-446655440000"
	const riUUID = "660e8400-e29b-41d4-a716-446655440001"
	const sgUUID = "770e8400-e29b-41d4-a716-446655440002"
	const ruleUUID = "880e8400-e29b-41d4-a716-446655440003"

	var capturedQuery string
	pdata := newTestModelSecProviderData(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/supply-chain-security-groups/"+scsgUUID+"/rule-instances" {
			capturedQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"rule_instances": []map[string]any{
					{
						"uuid":                riUUID,
						"tsg_id":              "123",
						"security_group_uuid": sgUUID,
						"security_rule_uuid":  ruleUUID,
						"artifact_type":       "SKILL",
						"state":               "ALLOWING",
						"field_values":        map[string]any{"approved_formats": []string{"safetensors"}},
						"rule": map[string]any{
							"uuid":          ruleUUID,
							"name":          "Prompt Injection in Skill",
							"description":   "Detects skill prompt injection",
							"rule_type":     "ARTIFACT",
							"artifact_type": "SKILL",
						},
						"created_at": "2026-12-17T00:00:00Z",
						"updated_at": "2026-12-17T01:00:00Z",
					},
				},
				"pagination": map[string]any{"total_items": 1},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	ds := NewSupplyChainGroupRuleInstancesDataSource()
	var sr datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &sr)
	var cr datasource.ConfigureResponse
	ds.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: pdata}, &cr)
	if cr.Diagnostics.HasError() {
		t.Fatal(cr.Diagnostics)
	}

	cfgModel := SupplyChainGroupRuleInstancesDataSourceModel{
		SupplyChainGroupUUID: types.StringValue(scsgUUID),
		ArtifactType:         types.StringValue("SKILL"),
		SecurityRuleUUID:     types.StringValue(ruleUUID),
		State:                types.StringValue("ALLOWING"),
		IsCustom:             types.BoolValue(false),
	}
	cfgState := tfsdk.State{Schema: sr.Schema}
	if d := cfgState.Set(ctx, cfgModel); d.HasError() {
		t.Fatal(d)
	}

	rr := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: cfgState.Raw}}, &rr)
	if rr.Diagnostics.HasError() {
		t.Fatalf("rule instances Read failed: %v", rr.Diagnostics)
	}
	for _, want := range []string{"artifact_type=SKILL", "security_rule_uuid=" + ruleUUID, "state=ALLOWING", "is_custom=false"} {
		if !strings.Contains(capturedQuery, want) {
			t.Fatalf("expected query param %q in %q", want, capturedQuery)
		}
	}

	var got SupplyChainGroupRuleInstancesDataSourceModel
	if d := rr.State.Get(ctx, &got); d.HasError() {
		t.Fatal(d)
	}
	if got.TotalCount.ValueInt64() != 1 || len(got.Items) != 1 {
		t.Fatalf("expected 1 rule instance, got total=%d items=%d", got.TotalCount.ValueInt64(), len(got.Items))
	}
	item := got.Items[0]
	if item.UUID.ValueString() != riUUID || item.RuleName.ValueString() != "Prompt Injection in Skill" || item.State.ValueString() != "ALLOWING" || item.ArtifactType.ValueString() != "SKILL" {
		t.Fatalf("unexpected rule instance item: %+v", item)
	}
	var fields map[string][]string
	if d := item.FieldValues.ElementsAs(ctx, &fields, false); d.HasError() {
		t.Fatal(d)
	}
	if len(fields["approved_formats"]) != 1 || fields["approved_formats"][0] != "safetensors" {
		t.Fatalf("unexpected field_values: %+v", fields)
	}
}
