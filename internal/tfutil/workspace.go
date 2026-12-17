package tfutil

import (
	"context"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const maxWorkspaceIDLen = 256

var workspaceIDPattern = regexp.MustCompile(`^[\x21-\x7e]{1,256}$`)

// IsValidWorkspaceID reports whether id is 1-256 visible ASCII bytes with no whitespace or control characters.
func IsValidWorkspaceID(id string) bool {
	if len(id) == 0 || len(id) > maxWorkspaceIDLen {
		return false
	}
	return workspaceIDPattern.MatchString(id)
}

// WorkspaceIDValidators returns Terraform string validators matching SDK v0.10.0 x-workspace-id rules.
func WorkspaceIDValidators() []validator.String {
	return []validator.String{
		stringvalidator.LengthBetween(1, maxWorkspaceIDLen),
		stringvalidator.RegexMatches(workspaceIDPattern, "workspace_id must be 1-256 visible ASCII characters without whitespace or control characters."),
	}
}

// WorkspaceIDRequiresReplace returns a plan modifier that:
//   - Keeps grandfathered legacy state (state == null) in place without replacement when omitted.
//   - Allows in-place adoption from legacy state (state == null) into adoptionSafeDefault
//     (or any initial workspace when adoptionSafeDefault is empty).
//   - Forces replacement when moving from legacy null state into a different non-default workspace
//     (when adoptionSafeDefault is set) or when switching between two distinct non-null workspaces.
func WorkspaceIDRequiresReplace(adoptionSafeDefault string) planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			if req.PlanValue.IsUnknown() || req.ConfigValue.IsNull() {
				return
			}
			if req.StateValue.IsNull() {
				if adoptionSafeDefault != "" && req.PlanValue.ValueString() != adoptionSafeDefault {
					resp.RequiresReplace = true
				}
				return
			}
			if !req.StateValue.Equal(req.PlanValue) {
				resp.RequiresReplace = true
			}
		},
		"Replace when moving a resource to a different workspace.",
		"Replace when moving a resource to a different workspace.",
	)
}

// WorkspaceIDSchemaAttribute builds the zero-breakage Optional+Computed workspace_id attribute
// used by existing Runtime and Red Team resources.
func WorkspaceIDSchemaAttribute(description string, adoptionSafeDefault string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: description,
		Validators:  WorkspaceIDValidators(),
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
			WorkspaceIDRequiresReplace(adoptionSafeDefault),
		},
	}
}

// RequireWorkspaceIDOnCreate enforces that newly created resources explicitly specify workspace_id,
// while grandfathering pre-existing state (including v0.13.0 state without workspace_id) in place.
func RequireWorkspaceIDOnCreate(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, resourceLabel string) {
	if !req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var ws types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("workspace_id"), &ws)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if ws.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("workspace_id"),
			"workspace_id is required for new "+resourceLabel,
			"Specify workspace_id using the workspace's IAM scope_name (for example prisma-airs_workspace.<name>.scope_name or \"workspace_default\") when creating a new "+resourceLabel+". Existing Terraform state without workspace_id remains supported in place without replacement.",
		)
	}
}

// SplitWorkspaceImportID parses optional "<workspace_id>/<resource_id>" import strings,
// returning ("", raw) when no valid workspace prefix is present.
func SplitWorkspaceImportID(raw string) (workspaceID, resourceID string) {
	ws, rest, ok := strings.Cut(raw, "/")
	if ok && rest != "" && IsValidWorkspaceID(ws) {
		return ws, rest
	}
	return "", raw
}
