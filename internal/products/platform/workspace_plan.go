package platform

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (r *workspaceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var old workspaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stage := old.ProvisioningStage.ValueString()
	scopeMissing := stage == "scope_missing"
	if scopeMissing && !old.ScopeOwned.ValueBool() {
		resp.Diagnostics.AddError(
			"External IAM scope is missing",
			"Restore the externally managed IAM scope before applying updates. The workspace identity is retained; Terraform will not replace the workspace or write IAM. Explicit destroy still removes state without IAM writes.",
		)
		return
	}
	if stage == "workspace_missing" || (scopeMissing && old.ScopeOwned.ValueBool()) {
		resp.RequiresReplace = append(resp.RequiresReplace, path.Root("id"))
		for _, key := range []string{"id", "status", "tsg_id", "created_at", "updated_at", "created_by", "scope_ownership_token", "provisioning_stage"} {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(key), types.StringUnknown())...)
		}
		for _, key := range []string{"is_default", "scope_owned", "scope_binding_ready"} {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(key), types.BoolUnknown())...)
		}
		return
	}
	if stage != "ready" {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("scope_owned"), types.BoolUnknown())...)
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("provisioning_stage"), types.StringUnknown())...)
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("scope_binding_ready"), types.BoolUnknown())...)
		if strings.HasPrefix(old.ID.ValueString(), "pending:") {
			for _, key := range []string{"id", "status", "tsg_id", "created_at", "updated_at", "created_by"} {
				resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(key), types.StringUnknown())...)
			}
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("is_default"), types.BoolUnknown())...)
		}
	}
}
