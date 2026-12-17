package platform

import (
	"context"
	"strings"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/iam"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func hasCanonicalWorkspaceBinding(resources []iam.IAMScopeResource, id string) bool {
	if id == "" || strings.HasPrefix(id, "pending:") {
		return false
	}
	for _, b := range resources {
		if b.ResourceType == string(iam.ResourceTypeAIRSWorkspace) && b.ResourceID == id {
			return true
		}
	}
	return false
}

func hasLegacyWorkspaceBinding(resources []iam.IAMScopeResource, slug string) bool {
	if slug == "" {
		return false
	}
	for _, b := range resources {
		if b.ResourceType == "workspace" && b.ResourceID == slug {
			return true
		}
	}
	return false
}

func bindingDedicatedToWorkspace(binding iam.IAMScopeResource, id, legacySlug string) bool {
	if binding.ResourceType == string(iam.ResourceTypeAIRSWorkspace) && id != "" && !strings.HasPrefix(id, "pending:") && binding.ResourceID == id {
		return true
	}
	return legacySlug != "" && binding.ResourceType == "workspace" && binding.ResourceID == legacySlug
}

func dedicatedScope(scope *iam.IAMScope, name, id, legacySlug, tenant string, requireCanonical bool, d *diag.Diagnostics) bool {
	if scope.Name != name || scope.TSGID != tenant {
		d.AddError("Unexpected IAM scope identity", "IAM scope name and tenant must match recorded ownership.")
		return false
	}
	canonicalFound := false
	for _, binding := range scope.Resources {
		if !bindingDedicatedToWorkspace(binding, id, legacySlug) {
			d.AddError("IAM scope is shared", "The dedicated IAM scope contains an unrelated resource binding. Resolve ownership explicitly; no IAM writes or deletions are permitted.")
			return false
		}
		if binding.ResourceType == string(iam.ResourceTypeAIRSWorkspace) && binding.ResourceID == id {
			canonicalFound = true
		}
	}
	if requireCanonical && !canonicalFound {
		d.AddError("Workspace binding is missing", "Explicit dedicated adoption requires an IAM scope already bound to this workspace UUID via airs_workspace.")
		return false
	}
	return true
}

func (r *workspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	parts := strings.Split(req.ID, "/")
	managed := len(parts) == 3 && parts[0] == "managed"
	if managed {
		parts = parts[1:]
	}
	if len(parts) < 1 || len(parts) > 2 || parts[0] == "" || (len(parts) == 2 && parts[1] == "") {
		resp.Diagnostics.AddError(
			"Invalid workspace import identity",
			"Use <workspace-uuid> or <workspace-uuid>/<scope-name> for external ownership, or managed/<workspace-uuid>/<scope-name> for explicit dedicated-scope adoption.",
		)
		return
	}
	workspaceID := parts[0]
	if !aisec.IsValidUUID(workspaceID) {
		resp.Diagnostics.AddError("Invalid workspace UUID", "Workspace import identity must start with a valid workspace UUID.")
		return
	}
	remote, err := r.client.Workspaces.Get(ctx, workspaceID)
	if err != nil {
		r.fail(&resp.Diagnostics, "import lookup", err)
		return
	}
	scopeName := remote.ScopeName
	if len(parts) == 2 {
		if scopeName != "" && scopeName != parts[1] {
			resp.Diagnostics.AddError("Workspace scope mismatch", "The import scope_name does not match the workspace's recorded scope_name.")
			return
		}
		scopeName = parts[1]
	}
	if scopeName == "" {
		resp.Diagnostics.AddError("Scope name is required", "The Workspace Service response omitted scope_name. Supply <workspace-uuid>/<scope-name>.")
		return
	}
	scope, err := r.client.IAM.Scopes.Get(ctx, scopeName)
	if err != nil {
		r.fail(&resp.Diagnostics, "import scope lookup", err)
		return
	}
	if scope.Name != scopeName || scope.TSGID != r.client.TSGID {
		resp.Diagnostics.AddError("Unexpected imported IAM scope", "The IAM scope name and tenant must match the configured provider.")
		return
	}
	if managed && !dedicatedScope(scope, scopeName, remote.ID, "", r.client.TSGID, true, &resp.Diagnostics) {
		return
	}
	mode := "external"
	if managed {
		mode = "managed"
	}
	m := workspaceModel{
		ScopeName:           types.StringValue(scopeName),
		ScopeManagement:     types.StringValue(mode),
		ScopeOwnershipToken: types.StringNull(),
		ScopeOwned:          types.BoolValue(managed),
		ScopeBindingReady:   types.BoolValue(hasCanonicalWorkspaceBinding(scope.Resources, remote.ID)),
		ProvisioningStage:   types.StringValue("ready"),
	}
	m = workspaceApplyRemote(m, remote, false)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}
