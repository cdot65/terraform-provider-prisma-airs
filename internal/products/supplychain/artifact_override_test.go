package supplychain

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestArtifactOverrideResourceCRUDAndImmutability(t *testing.T) {
	ctx := context.Background()
	const ovUUID = "990e8400-e29b-41d4-a716-446655440000"
	const scanUUID = "aa0e8400-e29b-41d4-a716-446655440000"
	fp := strings.Repeat("a", 64)

	var mu sync.Mutex
	exists := false
	var stored map[string]any
	failCreateSecret := false

	pdata := newTestModelSecProviderData(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/mgmt/v1/artifact-overrides":
			if failCreateSecret {
				failCreateSecret = false
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"TOP_SECRET_LEAK_XYZ"}`))
				return
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			var reason any
			if v, ok := body["reason"].(string); ok && v != "" {
				reason = v
			}
			stored = map[string]any{
				"uuid":               ovUUID,
				"tsg_id":             "123",
				"artifact_name":      body["artifact_name"],
				"artifact_type":      body["artifact_type"],
				"fingerprint":        body["fingerprint"],
				"decision":           body["decision"],
				"trusted_by":         body["trusted_by"],
				"reason":             reason,
				"original_scan_uuid": body["original_scan_uuid"],
				"created_by":         "svc@example.com",
				"version":            1,
				"created_at":         "2026-12-17T00:00:00Z",
				"updated_at":         "2026-12-17T00:00:00Z",
			}
			exists = true
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodGet && r.URL.Path == "/mgmt/v1/artifact-overrides/"+ovUUID:
			if !exists {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"message":"not found"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodDelete && r.URL.Path == "/mgmt/v1/artifact-overrides/"+ovUUID:
			exists = false
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	res := NewSupplyChainArtifactOverrideResource()
	var sr resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &sr)
	var cr resource.ConfigureResponse
	res.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: pdata}, &cr)
	if cr.Diagnostics.HasError() {
		t.Fatal(cr.Diagnostics)
	}

	// Verify error redaction.
	failCreateSecret = true
	planModel := SupplyChainArtifactOverrideResourceModel{
		ArtifactName:     types.StringValue("approved-skill"),
		ArtifactType:     types.StringValue("SKILL"),
		Fingerprint:      types.StringValue(fp),
		Decision:         types.StringValue("ALLOW"),
		TrustedBy:        types.StringValue("secops@example.com"),
		Reason:           types.StringValue(""), // explicit empty string canonicalized to null by API
		OriginalScanUUID: types.StringValue(scanUUID),
	}
	plan := tfsdk.Plan{Schema: sr.Schema}
	if d := plan.Set(ctx, planModel); d.HasError() {
		t.Fatal(d)
	}
	errResp := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: plan}, &errResp)
	if !errResp.Diagnostics.HasError() {
		t.Fatal("expected error on 500")
	}
	for _, d := range errResp.Diagnostics.Errors() {
		if strings.Contains(d.Detail(), "TOP_SECRET_LEAK_XYZ") {
			t.Fatalf("diagnostic leaked upstream body: %s", d.Detail())
		}
	}

	// Create succeeds and preserves explicit empty reason.
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", createResp.Diagnostics)
	}
	var created SupplyChainArtifactOverrideResourceModel
	if d := createResp.State.Get(ctx, &created); d.HasError() {
		t.Fatal(d)
	}
	if created.UUID.ValueString() != ovUUID || created.Reason.IsNull() || created.Reason.ValueString() != "" {
		t.Fatalf("unexpected created override state: %+v", created)
	}

	// Update must fail because overrides are immutable.
	updResp := resource.UpdateResponse{State: createResp.State}
	res.Update(ctx, resource.UpdateRequest{Plan: plan, State: createResp.State}, &updResp)
	if !updResp.Diagnostics.HasError() {
		t.Fatal("expected Update to fail for immutable artifact override")
	}

	// Import by UUID succeeds.
	impResp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
	res.(resource.ResourceWithImportState).ImportState(ctx, resource.ImportStateRequest{ID: ovUUID}, &impResp)
	if impResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", impResp.Diagnostics)
	}

	// Delete removes and verifies 404.
	delResp := resource.DeleteResponse{State: createResp.State}
	res.Delete(ctx, resource.DeleteRequest{State: createResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete failed: %v", delResp.Diagnostics)
	}

	// Read on deleted override removes resource from state.
	readResp := resource.ReadResponse{State: createResp.State}
	res.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || !readResp.State.Raw.IsNull() {
		t.Fatalf("expected 404 Read to clear state, diags=%v null=%v", readResp.Diagnostics, readResp.State.Raw.IsNull())
	}
}

func TestSupplyChainArtifactDataSources(t *testing.T) {
	ctx := context.Background()
	const ovUUID = "990e8400-e29b-41d4-a716-446655440000"
	const artUUID = "bb0e8400-e29b-41d4-a716-446655440000"
	const scanUUID = "cc0e8400-e29b-41d4-a716-446655440000"
	const scsgUUID = "550e8400-e29b-41d4-a716-446655440000"
	fp := strings.Repeat("b", 64)

	var ovQuery, artQuery, scanQuery string
	pdata := newTestModelSecProviderData(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mgmt/v1/artifact-overrides":
			ovQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"artifact_overrides": []map[string]any{
					{
						"uuid":          ovUUID,
						"tsg_id":        "123",
						"artifact_name": "trusted-skill",
						"artifact_type": "SKILL",
						"fingerprint":   fp,
						"decision":      "ALLOW",
						"trusted_by":    "secops@example.com",
						"created_by":    "svc",
						"version":       1,
						"created_at":    "2026-12-17T00:00:00Z",
						"updated_at":    "2026-12-17T00:00:00Z",
					},
				},
				"pagination": map[string]any{"total_items": 1},
			})
		case "/data/v1/artifacts":
			artQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"artifacts": []map[string]any{
					{
						"uuid":                        artUUID,
						"tsg_id":                      "123",
						"name":                        "coding-skill",
						"created_at":                  "2026-12-17T00:00:00Z",
						"updated_at":                  "2026-12-17T00:00:00Z",
						"latest_version_uuid":         ovUUID,
						"latest_version_revision":     "v1",
						"latest_version_fingerprint":  fp,
						"latest_version_outcome":      "ALLOWED",
						"latest_version_scan_time":    "2026-12-17T00:00:00Z",
						"latest_version_channels":     []string{"CI_CD"},
						"latest_version_source_types": []string{"LOCAL"},
					},
				},
				"count_capped": false,
				"pagination":   map[string]any{"total_items": 1},
			})
		case "/data/v1/artifact-scans":
			scanQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"scans": []map[string]any{
					{
						"uuid":             scanUUID,
						"tsg_id":           "123",
						"name":             "nightly-skill-scan",
						"status":           "COMPLETED",
						"source_type":      "LOCAL",
						"channel":          "CI_CD",
						"artifact_type":    "SKILL",
						"artifact_uuid":    artUUID,
						"scsg_uuid":        scsgUUID,
						"scsg_name":        "prod-scsg",
						"fingerprint":      fp,
						"eval_outcome":     "ALLOWED",
						"duration_seconds": 12,
						"created_at":       "2026-12-17T00:00:00Z",
						"updated_at":       "2026-12-17T00:00:00Z",
						"eval_summary": map[string]any{
							"override_applied": true,
							"rules_passed":     8,
							"rules_failed":     0,
							"total_rules":      8,
						},
					},
				},
				"count_capped": false,
				"pagination":   map[string]any{"total_items": 1},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// 1. Artifact Overrides DS.
	ovDS := NewSupplyChainArtifactOverridesDataSource()
	var ovSR datasource.SchemaResponse
	ovDS.Schema(ctx, datasource.SchemaRequest{}, &ovSR)
	var ovCR datasource.ConfigureResponse
	ovDS.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: pdata}, &ovCR)
	if ovCR.Diagnostics.HasError() {
		t.Fatal(ovCR.Diagnostics)
	}
	ovCfgState := tfsdk.State{Schema: ovSR.Schema}
	if d := ovCfgState.Set(ctx, SupplyChainArtifactOverridesDataSourceModel{
		ArtifactType: types.StringValue("SKILL"),
		TrustedBy:    types.StringValue("secops@example.com"),
	}); d.HasError() {
		t.Fatal(d)
	}
	ovRR := datasource.ReadResponse{State: tfsdk.State{Schema: ovSR.Schema}}
	ovDS.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: ovSR.Schema, Raw: ovCfgState.Raw}}, &ovRR)
	if ovRR.Diagnostics.HasError() {
		t.Fatalf("overrides DS failed: %v", ovRR.Diagnostics)
	}
	if !strings.Contains(ovQuery, "artifact_type=SKILL") || !strings.Contains(ovQuery, "trusted_by=secops%40example.com") {
		t.Fatalf("unexpected overrides query: %q", ovQuery)
	}

	// 2. Artifacts DS.
	artDS := NewSupplyChainArtifactsDataSource()
	var artSR datasource.SchemaResponse
	artDS.Schema(ctx, datasource.SchemaRequest{}, &artSR)
	var artCR datasource.ConfigureResponse
	artDS.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: pdata}, &artCR)
	if artCR.Diagnostics.HasError() {
		t.Fatal(artCR.Diagnostics)
	}
	artCfgState := tfsdk.State{Schema: artSR.Schema}
	if d := artCfgState.Set(ctx, SupplyChainArtifactsDataSourceModel{
		ArtifactType:             types.StringValue("SKILL"),
		SearchQuery:              types.StringValue("coding"),
		LatestVersionOutcomes:    types.ListNull(types.StringType),
		LatestVersionSourceTypes: types.ListNull(types.StringType),
		LatestVersionChannels:    types.ListNull(types.StringType),
		Limit:                    types.Int64Value(25),
	}); d.HasError() {
		t.Fatal(d)
	}
	artRR := datasource.ReadResponse{State: tfsdk.State{Schema: artSR.Schema}}
	artDS.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: artSR.Schema, Raw: artCfgState.Raw}}, &artRR)
	if artRR.Diagnostics.HasError() {
		t.Fatalf("artifacts DS failed: %v", artRR.Diagnostics)
	}
	if !strings.Contains(artQuery, "artifact_type=SKILL") || !strings.Contains(artQuery, "limit=25") {
		t.Fatalf("unexpected artifacts query: %q", artQuery)
	}

	// 3. Artifact Scans DS.
	scanDS := NewSupplyChainArtifactScansDataSource()
	var scanSR datasource.SchemaResponse
	scanDS.Schema(ctx, datasource.SchemaRequest{}, &scanSR)
	var scanCR datasource.ConfigureResponse
	scanDS.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: pdata}, &scanCR)
	if scanCR.Diagnostics.HasError() {
		t.Fatal(scanCR.Diagnostics)
	}
	statuses, _ := types.ListValueFrom(ctx, types.StringType, []string{"COMPLETED"})
	artTypes, _ := types.ListValueFrom(ctx, types.StringType, []string{"SKILL"})
	scanCfgState := tfsdk.State{Schema: scanSR.Schema}
	if d := scanCfgState.Set(ctx, SupplyChainArtifactScansDataSourceModel{
		Statuses:      statuses,
		ArtifactTypes: artTypes,
		Limit:         types.Int64Value(10),
	}); d.HasError() {
		t.Fatal(d)
	}
	scanRR := datasource.ReadResponse{State: tfsdk.State{Schema: scanSR.Schema}}
	scanDS.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: scanSR.Schema, Raw: scanCfgState.Raw}}, &scanRR)
	if scanRR.Diagnostics.HasError() {
		t.Fatalf("artifact scans DS failed: %v", scanRR.Diagnostics)
	}
	if !strings.Contains(scanQuery, "statuses=COMPLETED") || !strings.Contains(scanQuery, "artifact_types=SKILL") {
		t.Fatalf("unexpected artifact scans query: %q", scanQuery)
	}
}
