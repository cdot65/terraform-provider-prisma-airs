package platform

import (
	"context"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec/iam"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = &iamAccessPoliciesDataSource{}

type iamAccessPoliciesDataSource struct {
	client *Client
}

type iamAccessPoliciesDataSourceModel struct {
	Role       types.String `tfsdk:"role"`
	Principal  types.String `tfsdk:"principal"`
	ScopeName  types.String `tfsdk:"scope_name"`
	Items      types.List   `tfsdk:"items"`
	TotalCount types.Int64  `tfsdk:"total_count"`
}

func accessPolicyItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                     types.StringType,
		"principal":              types.StringType,
		"role":                   types.StringType,
		"resource":               types.StringType,
		"principal_type":         types.StringType,
		"principal_display_name": types.StringType,
	}
}

func (d *iamAccessPoliciesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_iam_access_policies"
}

func (d *iamAccessPoliciesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists SCM IAM access policies (/iam/v1/access_policies) with optional server-side role/principal filters and client-side scope_name PRN filtering.",
		Attributes: map[string]schema.Attribute{
			"role": schema.StringAttribute{
				Optional:    true,
				Description: "Optional SCM IAM role slug filter passed to the API.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1), stringvalidator.RegexMatches(workspaceNonBlankPattern, "Role filter must be a non-blank token.")},
			},
			"principal": schema.StringAttribute{
				Optional:    true,
				Description: "Optional principal email or identifier filter passed to the API.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1), stringvalidator.RegexMatches(workspaceNonBlankPattern, "Principal filter must be a non-blank token.")},
			},
			"scope_name": schema.StringAttribute{
				Optional:    true,
				Description: "Optional SCM IAM scope name filter matched against prn:<tsg_id>::::<scope_name>.",
				Validators:  []validator.String{stringvalidator.RegexMatches(workspaceScopePattern, "Use an IAM scope name, never a composite scope ID.")},
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Matching SCM IAM access policies.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                     schema.StringAttribute{Computed: true, Description: "Access policy identifier."},
						"principal":              schema.StringAttribute{Computed: true, Description: "Assigned principal."},
						"role":                   schema.StringAttribute{Computed: true, Description: "Assigned role slug."},
						"resource":               schema.StringAttribute{Computed: true, Description: "Target resource PRN."},
						"principal_type":         schema.StringAttribute{Computed: true, Description: "Principal type when reported."},
						"principal_display_name": schema.StringAttribute{Computed: true, Description: "Principal display name when reported."},
					},
				},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of returned matching access policies.",
			},
		},
	}
}

func (d *iamAccessPoliciesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, diags := product.Client[*Client](req.ProviderData, "platform", "Platform & Workspaces")
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *iamAccessPoliciesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var cfg iamAccessPoliciesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := iam.AccessPolicyListOptions{}
	if !cfg.Role.IsNull() && !cfg.Role.IsUnknown() {
		opts.Role = cfg.Role.ValueString()
	}
	if !cfg.Principal.IsNull() && !cfg.Principal.IsUnknown() {
		opts.Principal = cfg.Principal.ValueString()
	}

	var scopePRN string
	if !cfg.ScopeName.IsNull() && !cfg.ScopeName.IsUnknown() {
		prn, err := iam.ScopeResourcePRN(d.client.TSGID, cfg.ScopeName.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Invalid scope_name filter", err.Error())
			return
		}
		scopePRN = prn
	}

	list, err := d.client.IAM.AccessPolicies.List(ctx, opts)
	if err != nil {
		resp.Diagnostics.AddError("IAM access policy listing failed", platformError(err))
		return
	}

	attrTypes := accessPolicyItemAttrTypes()
	elems := make([]attr.Value, 0, len(list.Items))
	for _, item := range list.Items {
		if scopePRN != "" && item.Resource != scopePRN {
			continue
		}
		pType := types.StringNull()
		if item.PrincipalType != nil && *item.PrincipalType != "" {
			pType = types.StringValue(*item.PrincipalType)
		}
		pDisplay := types.StringNull()
		if item.PrincipalDisplayName != nil && *item.PrincipalDisplayName != "" {
			pDisplay = types.StringValue(*item.PrincipalDisplayName)
		}
		obj, diags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"id":                     types.StringValue(item.ID),
			"principal":              types.StringValue(item.Principal),
			"role":                   types.StringValue(item.Role),
			"resource":               types.StringValue(item.Resource),
			"principal_type":         pType,
			"principal_display_name": pDisplay,
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elems = append(elems, obj)
	}
	listVal, diags := types.ListValue(types.ObjectType{AttrTypes: attrTypes}, elems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	cfg.Items = listVal
	cfg.TotalCount = types.Int64Value(int64(len(elems)))
	resp.Diagnostics.Append(resp.State.Set(ctx, cfg)...)
}
