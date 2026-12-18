package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type gatewayWorkspaceSourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Slug                types.String `tfsdk:"slug"`
	Name                types.String `tfsdk:"name"`
	ScopeName           types.String `tfsdk:"scope_name"`
	ScopeManagement     types.String `tfsdk:"scope_management"`
	Description         types.String `tfsdk:"description"`
	Icon                types.String `tfsdk:"icon"`
	Defaults            types.Object `tfsdk:"defaults"`
	RateLimits          types.List   `tfsdk:"rate_limits"`
	UsageLimits         types.List   `tfsdk:"usage_limits"`
	ScopeOwnershipToken types.String `tfsdk:"scope_ownership_token"`
	ScopeOwned          types.Bool   `tfsdk:"scope_owned"`
	ScopeBindingReady   types.Bool   `tfsdk:"scope_binding_ready"`
	ProvisioningStage   types.String `tfsdk:"provisioning_stage"`
	Status              types.String `tfsdk:"status"`
	CreatedAt           types.String `tfsdk:"created_at"`
	LastUpdatedAt       types.String `tfsdk:"last_updated_at"`
}

func gatewayWorkspaceV0SourceSchema() *schema.Schema {
	return &schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":                    schema.StringAttribute{Computed: true},
			"slug":                  schema.StringAttribute{Computed: true},
			"name":                  schema.StringAttribute{Required: true},
			"scope_name":            schema.StringAttribute{Required: true},
			"scope_management":      schema.StringAttribute{Required: true},
			"description":           schema.StringAttribute{Optional: true},
			"icon":                  schema.StringAttribute{Optional: true},
			"scope_ownership_token": schema.StringAttribute{Computed: true},
			"scope_owned":           schema.BoolAttribute{Computed: true},
			"scope_binding_ready":   schema.BoolAttribute{Computed: true},
			"provisioning_stage":    schema.StringAttribute{Computed: true},
			"status":                schema.StringAttribute{Computed: true},
			"created_at":            schema.StringAttribute{Computed: true},
			"last_updated_at":       schema.StringAttribute{Computed: true},
			"defaults": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"config_id": schema.StringAttribute{Optional: true},
					"metadata":  schema.DynamicAttribute{Optional: true},
				},
			},
			"rate_limits": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type":  schema.StringAttribute{Required: true},
						"unit":  schema.StringAttribute{Required: true},
						"value": schema.Int64Attribute{Required: true},
					},
				},
			},
			"usage_limits": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type":                schema.StringAttribute{Required: true},
						"credit_limit":        schema.Float64Attribute{Required: true},
						"alert_threshold":     schema.Float64Attribute{Optional: true},
						"periodic_reset":      schema.StringAttribute{Optional: true},
						"periodic_reset_days": schema.Int64Attribute{Optional: true},
						"next_usage_reset_at": schema.StringAttribute{Optional: true},
					},
				},
			},
		},
	}
}

func (r *workspaceResource) MoveState(_ context.Context) []resource.StateMover {
	return []resource.StateMover{
		{
			SourceSchema: gatewayWorkspaceV0SourceSchema(),
			StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
				if req.SourceTypeName != "prisma-airs_gateway_workspace" {
					return
				}
				if req.SourceSchemaVersion != 0 {
					return
				}
				if !strings.HasSuffix(req.SourceProviderAddress, "/prisma-airs") {
					return
				}
				if req.SourceState == nil {
					resp.Diagnostics.AddError("Unable to read source workspace state", "Source prisma-airs_gateway_workspace state could not be decoded for MoveState.")
					return
				}
				var src gatewayWorkspaceSourceModel
				resp.Diagnostics.Append(req.SourceState.Get(ctx, &src)...)
				if resp.Diagnostics.HasError() {
					return
				}

				target := workspaceModel{
					ID:                  src.ID,
					Name:                src.Name,
					Description:         src.Description,
					ScopeName:           src.ScopeName,
					ScopeManagement:     src.ScopeManagement,
					IsDefault:           types.BoolNull(),
					Status:              src.Status,
					TSGID:               types.StringNull(),
					CreatedAt:           src.CreatedAt,
					UpdatedAt:           src.LastUpdatedAt,
					CreatedBy:           types.StringNull(),
					ScopeOwnershipToken: src.ScopeOwnershipToken,
					ScopeOwned:          src.ScopeOwned,
					ScopeBindingReady:   src.ScopeBindingReady,
					ProvisioningStage:   src.ProvisioningStage,
				}
				resp.Diagnostics.Append(resp.TargetState.Set(ctx, target)...)
				if resp.Diagnostics.HasError() {
					return
				}

				if !src.Slug.IsNull() && !src.Slug.IsUnknown() && src.Slug.ValueString() != "" {
					raw, err := json.Marshal(legacyGatewayPrivateData{Slug: src.Slug.ValueString()})
					if err != nil {
						resp.Diagnostics.AddError("Failed to record migrated gateway slug", err.Error())
						return
					}
					resp.Diagnostics.Append(resp.TargetPrivate.SetKey(ctx, legacyGatewayWorkspacePrivateKey, raw)...)
				}

				var dropped []string
				if !src.Icon.IsNull() && !src.Icon.IsUnknown() {
					dropped = append(dropped, "icon")
				}
				if !src.Defaults.IsNull() && !src.Defaults.IsUnknown() {
					dropped = append(dropped, "defaults")
				}
				if !src.RateLimits.IsNull() && !src.RateLimits.IsUnknown() {
					dropped = append(dropped, "rate_limits")
				}
				if !src.UsageLimits.IsNull() && !src.UsageLimits.IsUnknown() {
					dropped = append(dropped, "usage_limits")
				}
				if len(dropped) > 0 {
					resp.Diagnostics.AddWarning(
						"Legacy Gateway workspace settings are not managed by prisma-airs_workspace",
						fmt.Sprintf("Moved state from prisma-airs_gateway_workspace contained Gateway-only settings (%s). prisma-airs_workspace manages the parent AIRS Workspace Service record and does not read, update, or clear those Gateway settings remotely; their existing remote values remain untouched. Manage them with prisma-airs_gateway_workspace_settings (import with: terraform import prisma-airs_gateway_workspace_settings.<name> %s).", strings.Join(dropped, ", "), src.ID.ValueString()),
					)
				}
			},
		},
	}
}
