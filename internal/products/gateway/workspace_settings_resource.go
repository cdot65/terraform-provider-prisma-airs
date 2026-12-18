package gateway

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec"
	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	parity "github.com/cdot65/prisma-airs-go/aisec/parity/schema"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// workspaceSettingsResource attaches Gateway-only settings (defaults, icon,
// rate_limits, usage_limits) and exports Gateway's slug for an existing parent
// AIRS workspace without managing workspace lifecycle or IAM scopes.
type workspaceSettingsResource struct{ client *client }

var (
	_ resource.ResourceWithConfigure      = &workspaceSettingsResource{}
	_ resource.ResourceWithValidateConfig = &workspaceSettingsResource{}
	_ resource.ResourceWithImportState    = &workspaceSettingsResource{}
)

func (r *workspaceSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gateway_workspace_settings"
}

func (r *workspaceSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:      true,
			Description:   "AIRS workspace UUID matching workspace_id.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"workspace_id": schema.StringAttribute{
			Required:      true,
			Description:   "AIRS workspace UUID (for example prisma-airs_workspace.<name>.id) whose Gateway-specific settings are managed.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
		},
		"icon": schema.StringAttribute{
			Optional:    true,
			Description: "Gateway workspace icon. Removing a previously configured value clears it without altering the parent workspace name.",
		},
		"slug": schema.StringAttribute{
			Computed:      true,
			Description:   "Server-assigned AI Gateway workspace slug.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"status": schema.StringAttribute{
			Computed:    true,
			Description: "Remote AI Gateway workspace lifecycle status.",
		},
		"last_updated_at": schema.StringAttribute{
			Computed:    true,
			Description: "Last update timestamp reported by AI Gateway.",
		},
	}
	for k, a := range workspaceSettingsAttributes() {
		attrs[k] = a
	}
	resp.Schema = schema.Schema{
		Description: "Manages AI Gateway-only workspace settings (defaults, icon, rate_limits, and usage_limits) for a parent AIRS workspace created by prisma-airs_workspace. Destroying this resource clears only the settings it managed without archiving the workspace or modifying IAM scopes.",
		Attributes:  attrs,
	}
}

func (r *workspaceSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, d := product.Client[*client](req.ProviderData, "gateway", "AI Gateway")
	resp.Diagnostics.Append(d...)
	r.client = c
}

func (r *workspaceSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m types.Object
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if v, ok := m.Attributes()["workspace_id"]; ok && !v.IsNull() && !v.IsUnknown() {
		if strings.TrimSpace(v.(types.String).ValueString()) == "" {
			resp.Diagnostics.AddError("Blank workspace_id", "workspace_id must be a non-empty AIRS workspace UUID.")
		}
	}
	validateWorkspaceSettings(m, &resp.Diagnostics)
}

func (r *workspaceSettingsResource) detail(ctx context.Context, id string) (document, error) {
	return readSDK(r.client.sdk.Workspaces.Get(ctx, id, gw.WorkspaceGetOptions{Plane: gw.WorkspaceAdmin}))
}

func (r *workspaceSettingsResource) fail(d *diag.Diagnostics, action string, e error) {
	d.AddError("Gateway workspace settings "+action+" failed", gatewayError(e))
}

func (r *workspaceSettingsResource) emptyModel(ctx context.Context) types.Object {
	var s resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &s)
	ts := map[string]attr.Type{}
	values := map[string]attr.Value{}
	for k, a := range s.Schema.Attributes {
		ts[k] = a.GetType()
		values[k], _ = nullNative(ctx, ts[k])
	}
	return types.ObjectValueMust(ts, values)
}

func workspaceSettingsState(ctx context.Context, m types.Object, wsID string, remote document) types.Object {
	a := m.Attributes()
	id := wsID
	if v, ok := remote["id"].(string); ok && v != "" {
		id = v
	}
	a["id"] = types.StringValue(id)
	a["workspace_id"] = types.StringValue(wsID)

	if v, ok := remote["slug"].(string); ok && v != "" {
		a["slug"] = types.StringValue(v)
	} else {
		a["slug"] = types.StringNull()
	}

	status, _ := remote["status"].(string)
	if status == "" {
		status = "active"
	}
	a["status"] = types.StringValue(status)

	if v, ok := remote["last_updated_at"].(string); ok && v != "" {
		a["last_updated_at"] = types.StringValue(v)
	} else {
		a["last_updated_at"] = types.StringNull()
	}

	return types.ObjectValueMust(m.AttributeTypes(ctx), a)
}

func (r *workspaceSettingsResource) applyChanges(ctx context.Context, wsID string, plan, baseline types.Object, d *diag.Diagnostics) (document, gw.WorkspaceClearSettingsRequest, bool) {
	b, clear, err := workspaceSettingsChanges(plan, baseline)
	if err != nil {
		r.fail(d, "validation", err)
		return nil, clear, false
	}
	// Validate the entire desired write before any clearing mutation.
	var update gw.WorkspaceUpdateRequest
	if len(b) > 0 {
		update, err = workspaceDecode[gw.WorkspaceUpdateRequest](b)
		if err != nil {
			r.fail(d, "validation", &inputShapeError{field: "settings", detail: "do not match the workspace contract"})
			return nil, clear, false
		}
		if err = parity.Validate("GatewayWorkspaceUpdateRequestSchema", update); err != nil {
			r.fail(d, "validation", &inputShapeError{field: "settings", detail: "do not satisfy the workspace contract"})
			return nil, clear, false
		}
	}
	if workspaceAnyClear(clear) {
		if err = r.client.sdk.Workspaces.ClearSettings(ctx, wsID, clear); err != nil {
			r.fail(d, "clearing", err)
			return nil, clear, false
		}
	}
	if len(b) > 0 {
		if err = r.client.sdk.Workspaces.Update(ctx, wsID, update); err != nil {
			r.fail(d, "update", err)
			return nil, clear, false
		}
	}
	if !workspaceAnyClear(clear) && len(b) == 0 {
		return nil, clear, true
	}
	remote, err := r.detail(ctx, wsID)
	if err != nil {
		r.fail(d, "read after write", err)
		return nil, clear, false
	}
	if err = workspaceConfirmRemovals(plan, remote, clear); err != nil {
		r.fail(d, "clearing confirmation", err)
		return nil, clear, false
	}
	return remote, clear, true
}

func (r *workspaceSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var m types.Object
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	wsID := workspaceValue(m, "workspace_id")
	remote, err := r.detail(ctx, wsID)
	if err != nil {
		r.fail(&resp.Diagnostics, "workspace lookup", err)
		return
	}
	if status, _ := remote["status"].(string); status == "archived" {
		resp.Diagnostics.AddError("Workspace is archived", "AI Gateway workspace settings cannot be attached to an archived workspace.")
		return
	}

	written, _, ok := r.applyChanges(ctx, wsID, m, r.emptyModel(ctx), &resp.Diagnostics)
	if !ok {
		return
	}
	if written != nil {
		remote = written
		m, err = workspaceReadSettings(ctx, m, remote, true)
		if err != nil {
			r.fail(&resp.Diagnostics, "confirmation", err)
			return
		}
	}
	m = workspaceSettingsState(ctx, m, wsID, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *workspaceSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var m types.Object
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	wsID := workspaceValue(m, "workspace_id")
	if wsID == "" {
		wsID = workspaceValue(m, "id")
	}
	remote, err := r.detail(ctx, wsID)
	if aisec.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		r.fail(&resp.Diagnostics, "refresh", err)
		return
	}
	if status, _ := remote["status"].(string); status == "archived" {
		resp.State.RemoveResource(ctx)
		return
	}
	m, err = workspaceReadSettings(ctx, m, remote, false)
	if err != nil {
		r.fail(&resp.Diagnostics, "refresh", err)
		return
	}
	m = workspaceSettingsState(ctx, m, wsID, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *workspaceSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var m, old types.Object
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	wsID := workspaceValue(m, "workspace_id")
	remote, _, ok := r.applyChanges(ctx, wsID, m, old, &resp.Diagnostics)
	if !ok {
		return
	}
	var err error
	if remote == nil {
		remote, err = r.detail(ctx, wsID)
		if err != nil {
			r.fail(&resp.Diagnostics, "read after update", err)
			return
		}
	}
	m, err = workspaceReadSettings(ctx, m, remote, true)
	if err != nil {
		r.fail(&resp.Diagnostics, "confirmation", err)
		return
	}
	m = workspaceSettingsState(ctx, m, wsID, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *workspaceSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var m types.Object
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	wsID := workspaceValue(m, "workspace_id")
	if wsID == "" {
		wsID = workspaceValue(m, "id")
	}
	attrs := m.Attributes()
	clear := gw.WorkspaceClearSettingsRequest{
		Icon:        !attrs["icon"].IsNull(),
		Defaults:    !attrs["defaults"].IsNull(),
		RateLimits:  !attrs["rate_limits"].IsNull(),
		UsageLimits: !attrs["usage_limits"].IsNull(),
	}
	if workspaceAnyClear(clear) {
		remote, err := r.detail(ctx, wsID)
		if aisec.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		if err != nil {
			r.fail(&resp.Diagnostics, "delete preflight", err)
			return
		}
		if status, _ := remote["status"].(string); status == "archived" {
			resp.State.RemoveResource(ctx)
			return
		}
		if err = r.client.sdk.Workspaces.ClearSettings(ctx, wsID, clear); err != nil {
			if aisec.IsNotFound(err) {
				resp.State.RemoveResource(ctx)
				return
			}
			r.fail(&resp.Diagnostics, "clearing", err)
			return
		}
		remote, err = r.detail(ctx, wsID)
		if aisec.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		if err != nil {
			r.fail(&resp.Diagnostics, "read after delete", err)
			return
		}
		if status, _ := remote["status"].(string); status != "archived" {
			if err = workspaceConfirmRemovals(r.emptyModel(ctx), remote, clear); err != nil {
				r.fail(&resp.Diagnostics, "clearing confirmation", err)
				return
			}
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *workspaceSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	wsID := strings.TrimSpace(req.ID)
	if wsID == "" || strings.Contains(wsID, "/") {
		resp.Diagnostics.AddError("Invalid workspace settings import identity", "Use <workspace-uuid> to import AI Gateway workspace settings.")
		return
	}
	remote, err := r.detail(ctx, wsID)
	if err != nil {
		r.fail(&resp.Diagnostics, "import lookup", err)
		return
	}
	if status, _ := remote["status"].(string); status == "archived" {
		resp.Diagnostics.AddError("Workspace is archived", "Archived workspaces cannot be imported into prisma-airs_gateway_workspace_settings.")
		return
	}

	m := r.emptyModel(ctx)
	a := m.Attributes()

	if icon, ok := remote["icon"].(string); ok && icon != "" {
		a["icon"] = types.StringValue(icon)
	}

	if rawDefaults, ok := remote["defaults"].(map[string]any); ok {
		if routingCredentials(rawDefaults["metadata"]) {
			r.fail(&resp.Diagnostics, "import", &inputShapeError{field: "defaults.metadata", detail: "contains an embedded credential remotely; remove it before importing"})
			return
		}
		cfgID, _ := rawDefaults["config_id"].(string)
		meta, _ := rawDefaults["metadata"].(map[string]any)
		if cfgID != "" || len(meta) > 0 {
			doc := map[string]any{
				"config_id": rawDefaults["config_id"],
				"metadata":  rawDefaults["metadata"],
			}
			if len(meta) == 0 {
				doc["metadata"] = nil
			}
			mapped, err := readTypedObject(ctx, doc, a["defaults"].(types.Object))
			if err != nil {
				r.fail(&resp.Diagnostics, "import defaults", err)
				return
			}
			a["defaults"] = mapped
		}
	}

	for _, key := range []string{"rate_limits", "usage_limits"} {
		rows, ok := remote[key].([]any)
		if !ok || len(rows) == 0 {
			continue
		}
		listNull := a[key].(types.List)
		elemType := listNull.ElementType(ctx).(types.ObjectType)
		items := make([]attr.Value, len(rows))
		for i, row := range rows {
			item, err := readTypedObject(ctx, row, types.ObjectNull(elemType.AttrTypes))
			if err != nil {
				r.fail(&resp.Diagnostics, "import "+key, err)
				return
			}
			items[i] = item
		}
		listVal, diags := types.ListValue(elemType, items)
		if diags.HasError() {
			r.fail(&resp.Diagnostics, "import "+key, fmt.Errorf("cannot build %s list", key))
			return
		}
		a[key] = listVal
	}

	hydrated := types.ObjectValueMust(m.AttributeTypes(ctx), a)
	hydrated = workspaceSettingsState(ctx, hydrated, wsID, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, hydrated)...)
}
