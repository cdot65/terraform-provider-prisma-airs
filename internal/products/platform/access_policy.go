package platform

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/iam"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/cdot65/prisma-airs-provider/internal/tfutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure      = &iamAccessPolicyResource{}
	_ resource.ResourceWithValidateConfig = &iamAccessPolicyResource{}
	_ resource.ResourceWithImportState    = &iamAccessPolicyResource{}
)

type iamAccessPolicyResource struct {
	client *Client
}

type iamAccessPolicyModel struct {
	ID                   types.String `tfsdk:"id"`
	Principal            types.String `tfsdk:"principal"`
	Role                 types.String `tfsdk:"role"`
	ScopeName            types.String `tfsdk:"scope_name"`
	TenantRoot           types.Bool   `tfsdk:"tenant_root"`
	Resource             types.String `tfsdk:"resource"`
	PrincipalType        types.String `tfsdk:"principal_type"`
	PrincipalDisplayName types.String `tfsdk:"principal_display_name"`
}

func (r *iamAccessPolicyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_iam_access_policy"
}

func (r *iamAccessPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an SCM IAM access policy (/iam/v1/access_policies) granting a role to a principal on a workspace scope PRN, tenant root PRN, or explicit PRN. Access policies are immutable; changing any input forces replacement.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "SCM IAM access policy identifier.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"principal": schema.StringAttribute{
				Required:      true,
				Description:   "Service account email or user principal receiving the role assignment.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(workspaceNonBlankPattern, "Principal must be a non-blank token."),
				},
			},
			"role": schema.StringAttribute{
				Required:      true,
				Description:   "SCM IAM role slug (for example superuser, view_only_admin, or a custom role slug).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(workspaceNonBlankPattern, "Role must be a non-blank token."),
				},
			},
			"scope_name": schema.StringAttribute{
				Optional:      true,
				Description:   "SCM IAM scope name to target (expands to prn:<tsg_id>::::<scope_name>). Mutually exclusive with tenant_root and resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(workspaceScopePattern, "Use an IAM scope name, never a composite scope ID."),
				},
			},
			"tenant_root": schema.BoolAttribute{
				Optional:      true,
				Description:   "When true, targets the tenant root PRN (prn:<tsg_id>::::). Mutually exclusive with scope_name and resource.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"resource": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Explicit SCM IAM resource PRN (for example prn:<tsg_id>::::<scope_name>). Computed automatically when scope_name or tenant_root is set; mutually exclusive with them in configuration.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(workspaceNonBlankPattern, "Resource PRN must be a non-blank token."),
				},
			},
			"principal_type": schema.StringAttribute{
				Computed:      true,
				Description:   "Principal type reported by SCM IAM when available.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"principal_display_name": schema.StringAttribute{
				Computed:      true,
				Description:   "Principal display name reported by SCM IAM when available.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *iamAccessPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, diags := product.Client[*Client](req.ProviderData, "platform", "Platform & Workspaces")
	resp.Diagnostics.Append(diags...)
	r.client = c
}

func (r *iamAccessPolicyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var cfg iamAccessPolicyModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !cfg.TenantRoot.IsNull() && !cfg.TenantRoot.IsUnknown() && !cfg.TenantRoot.ValueBool() {
		resp.Diagnostics.AddAttributeError(
			path.Root("tenant_root"),
			"Invalid tenant_root value",
			"Set tenant_root = true to target the tenant root PRN, or omit tenant_root and specify scope_name or resource.",
		)
		return
	}

	// Skip cross-attribute exclusivity check if any target attribute is unknown during plan.
	if cfg.ScopeName.IsUnknown() || cfg.TenantRoot.IsUnknown() || cfg.Resource.IsUnknown() {
		return
	}
	targets := 0
	if !cfg.ScopeName.IsNull() {
		targets++
	}
	if !cfg.TenantRoot.IsNull() && cfg.TenantRoot.ValueBool() {
		targets++
	}
	if !cfg.Resource.IsNull() {
		targets++
	}
	if targets == 0 {
		resp.Diagnostics.AddError(
			"Missing access policy target",
			"Specify exactly one of scope_name, tenant_root = true, or resource.",
		)
	} else if targets > 1 {
		resp.Diagnostics.AddError(
			"Conflicting access policy targets",
			"Specify only one of scope_name, tenant_root = true, or resource.",
		)
	}
}

func applyAccessPolicyRemote(m iamAccessPolicyModel, remote *iam.AccessPolicy) iamAccessPolicyModel {
	m.ID = types.StringValue(remote.ID)
	m.Principal = types.StringValue(remote.Principal)
	m.Role = types.StringValue(remote.Role)
	m.Resource = types.StringValue(remote.Resource)
	if remote.PrincipalType != nil && *remote.PrincipalType != "" {
		m.PrincipalType = types.StringValue(*remote.PrincipalType)
	} else {
		m.PrincipalType = types.StringNull()
	}
	if remote.PrincipalDisplayName != nil && *remote.PrincipalDisplayName != "" {
		m.PrincipalDisplayName = types.StringValue(*remote.PrincipalDisplayName)
	} else {
		m.PrincipalDisplayName = types.StringNull()
	}
	return m
}

func (r *iamAccessPolicyResource) resolveTargetPRN(m iamAccessPolicyModel) (string, error) {
	if !m.ScopeName.IsNull() && !m.ScopeName.IsUnknown() {
		return iam.ScopeResourcePRN(r.client.TSGID, m.ScopeName.ValueString())
	}
	if !m.TenantRoot.IsNull() && !m.TenantRoot.IsUnknown() && m.TenantRoot.ValueBool() {
		return iam.TenantResourcePRN(r.client.TSGID)
	}
	if !m.Resource.IsNull() && !m.Resource.IsUnknown() {
		return m.Resource.ValueString(), nil
	}
	return "", fmt.Errorf("exactly one of scope_name, tenant_root = true, or resource must be set")
}

func (r *iamAccessPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var plan iamAccessPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	targetPRN, err := r.resolveTargetPRN(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid IAM access policy target", err.Error())
		return
	}
	created, err := r.client.IAM.AccessPolicies.Create(ctx, iam.AccessPolicyCreateRequest{
		Principal: plan.Principal.ValueString(),
		Role:      plan.Role.ValueString(),
		Resource:  targetPRN,
	})
	if err != nil {
		resp.Diagnostics.AddError("IAM access policy creation failed", platformError(err))
		return
	}
	if created.ID == "" {
		resp.Diagnostics.AddError("IAM access policy creation returned no ID", "The service did not return a policy identifier; verify the remote outcome before retrying.")
		return
	}
	state := applyAccessPolicyRemote(plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Refresh via Get to confirm server-persisted state.
	confirmed, err := r.client.IAM.AccessPolicies.Get(ctx, created.ID)
	if err != nil {
		resp.Diagnostics.AddError("IAM access policy confirmation failed", platformError(err)+" The created policy ID has been saved to state.")
		return
	}
	state = applyAccessPolicyRemote(state, confirmed)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *iamAccessPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var state iamAccessPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.IAM.AccessPolicies.Get(ctx, state.ID.ValueString())
	if aisec.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("IAM access policy refresh failed", platformError(err))
		return
	}
	state = applyAccessPolicyRemote(state, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *iamAccessPolicyResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("IAM access policies are immutable", "All configurable attributes require replacement; in-place update is not supported by SCM IAM.")
}

func (r *iamAccessPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var state iamAccessPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.ID.ValueString()
	err := r.client.IAM.AccessPolicies.Delete(ctx, id)
	tfutil.FinishDelete(ctx, err, "IAM access policy", func(checkCtx context.Context) (bool, error) {
		_, getErr := r.client.IAM.AccessPolicies.Get(checkCtx, id)
		if aisec.IsNotFound(getErr) {
			return true, nil
		}
		if getErr != nil {
			return false, fmt.Errorf("%s", platformError(getErr))
		}
		return false, nil
	}, &resp.Diagnostics)
}

func (r *iamAccessPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := iam.ValidateAccessPolicyID(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid IAM access policy import ID", "Provide a valid IAM access policy identifier.")
		return
	}
	remote, err := r.client.IAM.AccessPolicies.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("IAM access policy import lookup failed", platformError(err))
		return
	}
	state := iamAccessPolicyModel{
		ScopeName:  types.StringNull(),
		TenantRoot: types.BoolNull(),
	}
	tenantPrefix := "prn:" + r.client.TSGID + "::::"
	if remote.Resource == tenantPrefix {
		state.TenantRoot = types.BoolValue(true)
	} else if strings.HasPrefix(remote.Resource, tenantPrefix) {
		scopeCandidate := strings.TrimPrefix(remote.Resource, tenantPrefix)
		if iam.ValidateScopeName(scopeCandidate) == nil {
			state.ScopeName = types.StringValue(scopeCandidate)
		}
	}
	state = applyAccessPolicyRemote(state, remote)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
