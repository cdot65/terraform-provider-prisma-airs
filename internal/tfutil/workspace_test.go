package tfutil

import (
	"context"
	"strings"
	"testing"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestIsValidWorkspaceID(t *testing.T) {
	valid := []string{
		"workspace_default",
		"67dc591a-9bdf-4460-ac93-ab6e3c1ae250",
		strings.Repeat("a", 256),
		"ws:prod/1",
	}
	for _, id := range valid {
		if !IsValidWorkspaceID(id) {
			t.Errorf("expected %q to be valid workspace ID", id)
		}
	}
	invalid := []string{
		"",
		"has space",
		"has\ttab",
		"has\nnewline",
		strings.Repeat("a", 257),
	}
	for _, id := range invalid {
		if IsValidWorkspaceID(id) {
			t.Errorf("expected %q to be rejected as workspace ID", id)
		}
	}
}

func TestWorkspaceIDRequiresReplaceModifier(t *testing.T) {
	ctx := context.Background()
	runModifier := func(adoptionDefault string, stateVal, configVal, planVal types.String) bool {
		t.Helper()
		mod := WorkspaceIDRequiresReplace(adoptionDefault)
		objType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"workspace_id": tftypes.String}}
		nonNull := func(v types.String) tftypes.Value {
			if v.IsNull() {
				return tftypes.NewValue(objType, map[string]tftypes.Value{"workspace_id": tftypes.NewValue(tftypes.String, nil)})
			}
			return tftypes.NewValue(objType, map[string]tftypes.Value{"workspace_id": tftypes.NewValue(tftypes.String, v.ValueString())})
		}
		var resp planmodifier.StringResponse
		mod.PlanModifyString(ctx, planmodifier.StringRequest{
			Path:        path.Root("workspace_id"),
			State:       tfsdk.State{Raw: nonNull(stateVal)},
			Config:      tfsdk.Config{Raw: nonNull(configVal)},
			Plan:        tfsdk.Plan{Raw: nonNull(planVal)},
			StateValue:  stateVal,
			ConfigValue: configVal,
			PlanValue:   planVal,
		}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		return resp.RequiresReplace
	}

	// Runtime semantics: adoptionSafeDefault = "workspace_default".
	if runModifier(aisec.DefaultWorkspaceID, types.StringNull(), types.StringNull(), types.StringNull()) {
		t.Error("grandfathered null -> null must not require replace")
	}
	if runModifier(aisec.DefaultWorkspaceID, types.StringNull(), types.StringValue(aisec.DefaultWorkspaceID), types.StringValue(aisec.DefaultWorkspaceID)) {
		t.Error("adopting null -> workspace_default must not require replace")
	}
	if !runModifier(aisec.DefaultWorkspaceID, types.StringNull(), types.StringValue("ws-custom"), types.StringValue("ws-custom")) {
		t.Error("moving null -> non-default runtime workspace must require replace")
	}
	if !runModifier(aisec.DefaultWorkspaceID, types.StringValue("ws-a"), types.StringValue("ws-b"), types.StringValue("ws-b")) {
		t.Error("switching ws-a -> ws-b must require replace")
	}
	if runModifier(aisec.DefaultWorkspaceID, types.StringValue("ws-a"), types.StringValue("ws-a"), types.StringValue("ws-a")) {
		t.Error("unchanged ws-a must not require replace")
	}

	// Red Team semantics: adoptionSafeDefault = "" (first explicit adoption from legacy null is in-place; switching real workspaces replaces).
	if runModifier("", types.StringNull(), types.StringValue("67dc591a-9bdf-4460-ac93-ab6e3c1ae250"), types.StringValue("67dc591a-9bdf-4460-ac93-ab6e3c1ae250")) {
		t.Error("adopting legacy null Red Team state to a workspace UUID must not require replace")
	}
	if !runModifier("", types.StringValue("ws-a"), types.StringValue("ws-b"), types.StringValue("ws-b")) {
		t.Error("switching Red Team ws-a -> ws-b must require replace")
	}
}

func TestRequireWorkspaceIDOnCreate(t *testing.T) {
	ctx := context.Background()
	s := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"workspace_id": WorkspaceIDSchemaAttribute("workspace", aisec.DefaultWorkspaceID),
		},
	}
	objType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"workspace_id": tftypes.String}}
	makeVal := func(v any) tftypes.Value {
		return tftypes.NewValue(objType, map[string]tftypes.Value{
			"workspace_id": tftypes.NewValue(tftypes.String, v),
		})
	}
	nullRoot := tftypes.NewValue(objType, nil)

	// 1. Create with null workspace_id -> error.
	var resp1 resource.ModifyPlanResponse
	RequireWorkspaceIDOnCreate(ctx, resource.ModifyPlanRequest{
		State:  tfsdk.State{Schema: s, Raw: nullRoot},
		Config: tfsdk.Config{Schema: s, Raw: makeVal(nil)},
		Plan:   tfsdk.Plan{Schema: s, Raw: makeVal(nil)},
	}, &resp1, "test resource")
	if !resp1.Diagnostics.HasError() {
		t.Fatal("expected error on Create when workspace_id is null")
	}
	detail := resp1.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "prisma-airs_workspace.<name>.scope_name") || strings.Contains(detail, "prisma-airs_workspace.<name>.id") {
		t.Fatalf("expected RequireWorkspaceIDOnCreate diagnostic to recommend scope_name (not workspace UUID), got: %q", detail)
	}

	// 2. Create with unknown workspace_id (referencing prisma-airs_workspace.x.id) -> allowed.
	var resp2 resource.ModifyPlanResponse
	RequireWorkspaceIDOnCreate(ctx, resource.ModifyPlanRequest{
		State:  tfsdk.State{Schema: s, Raw: nullRoot},
		Config: tfsdk.Config{Schema: s, Raw: makeVal(tftypes.UnknownValue)},
		Plan:   tfsdk.Plan{Schema: s, Raw: makeVal(tftypes.UnknownValue)},
	}, &resp2, "test resource")
	if resp2.Diagnostics.HasError() {
		t.Fatalf("unknown workspace_id reference on Create must be allowed: %v", resp2.Diagnostics)
	}

	// 3. Create with known workspace_id -> allowed.
	var resp3 resource.ModifyPlanResponse
	RequireWorkspaceIDOnCreate(ctx, resource.ModifyPlanRequest{
		State:  tfsdk.State{Schema: s, Raw: nullRoot},
		Config: tfsdk.Config{Schema: s, Raw: makeVal("ws-1")},
		Plan:   tfsdk.Plan{Schema: s, Raw: makeVal("ws-1")},
	}, &resp3, "test resource")
	if resp3.Diagnostics.HasError() {
		t.Fatalf("known workspace_id on Create must be allowed: %v", resp3.Diagnostics)
	}

	// 4. Existing state with null workspace_id -> grandfathered (no error).
	var resp4 resource.ModifyPlanResponse
	RequireWorkspaceIDOnCreate(ctx, resource.ModifyPlanRequest{
		State:  tfsdk.State{Schema: s, Raw: makeVal(nil)},
		Config: tfsdk.Config{Schema: s, Raw: makeVal(nil)},
		Plan:   tfsdk.Plan{Schema: s, Raw: makeVal(nil)},
	}, &resp4, "test resource")
	if resp4.Diagnostics.HasError() {
		t.Fatalf("grandfathered existing state with null workspace_id must be allowed: %v", resp4.Diagnostics)
	}

	// 5. Destroy (null Plan) -> allowed.
	var resp5 resource.ModifyPlanResponse
	RequireWorkspaceIDOnCreate(ctx, resource.ModifyPlanRequest{
		State:  tfsdk.State{Schema: s, Raw: makeVal(nil)},
		Config: tfsdk.Config{Schema: s, Raw: nullRoot},
		Plan:   tfsdk.Plan{Schema: s, Raw: nullRoot},
	}, &resp5, "test resource")
	if resp5.Diagnostics.HasError() {
		t.Fatalf("destroy must never be blocked: %v", resp5.Diagnostics)
	}
}
