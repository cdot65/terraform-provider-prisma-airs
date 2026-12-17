package platform

import (
	"context"
	"fmt"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec"
	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSourceWithConfigure = &workspaceDataSource{}
	_ datasource.DataSourceWithConfigure = &workspacesDataSource{}
)

type workspaceDataSource struct {
	client *Client
}

type workspaceDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	ExactName   types.String `tfsdk:"exact_name"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	ScopeName   types.String `tfsdk:"scope_name"`
	IsDefault   types.Bool   `tfsdk:"is_default"`
	Status      types.String `tfsdk:"status"`
	TSGID       types.String `tfsdk:"tsg_id"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	CreatedBy   types.String `tfsdk:"created_by"`
}

func (d *workspaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (d *workspaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads safe metadata for a single Prisma AIRS workspace from the AIRS Workspace Service (/airs/workspace/v1) by UUID or exact_name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Workspace UUID to read. Exactly one of id or exact_name must be set.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("exact_name")),
					stringvalidator.LengthAtLeast(1),
				},
			},
			"exact_name": schema.StringAttribute{
				Optional:    true,
				Description: "Exact workspace display name to look up. Exactly one of id or exact_name must be set.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"name":        schema.StringAttribute{Computed: true, Description: "Workspace display name."},
			"description": schema.StringAttribute{Computed: true, Description: "Workspace description, or null when unset."},
			"scope_name":  schema.StringAttribute{Computed: true, Description: "SCM IAM scope name bound to the workspace."},
			"is_default":  schema.BoolAttribute{Computed: true, Description: "Whether this is the tenant default workspace."},
			"status":      schema.StringAttribute{Computed: true, Description: "Remote workspace status."},
			"tsg_id":      schema.StringAttribute{Computed: true, Description: "Tenant Service Group ID."},
			"created_at":  schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
			"updated_at":  schema.StringAttribute{Computed: true, Description: "Last update timestamp, or null when never updated."},
			"created_by":  schema.StringAttribute{Computed: true, Description: "Creator identifier."},
		},
	}
}

func (d *workspaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, diags := product.Client[*Client](req.ProviderData, "platform", "Platform & Workspaces")
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *workspaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var cfg workspaceDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var remote *gw.WorkspaceServiceWorkspace
	var err error
	if !cfg.ID.IsNull() && !cfg.ID.IsUnknown() {
		id := cfg.ID.ValueString()
		if !aisec.IsValidUUID(id) {
			resp.Diagnostics.AddError("Invalid workspace UUID", "id must be a valid workspace UUID.")
			return
		}
		remote, err = d.client.Workspaces.Get(ctx, id)
		if err != nil {
			resp.Diagnostics.AddError("Workspace lookup failed", platformError(err))
			return
		}
	} else {
		exactName := cfg.ExactName.ValueString()
		page, err := d.client.Workspaces.List(ctx, gw.WorkspaceServiceListOptions{ExactName: exactName, Limit: 100})
		if err != nil {
			resp.Diagnostics.AddError("Workspace lookup failed", platformError(err))
			return
		}
		var matches []gw.WorkspaceServiceWorkspace
		for _, ws := range page.Workspaces {
			if ws.Name == exactName {
				matches = append(matches, ws)
			}
		}
		if len(matches) == 0 {
			resp.Diagnostics.AddError("Workspace not found", fmt.Sprintf("No workspace matched exact_name %q.", exactName))
			return
		}
		if len(matches) > 1 {
			resp.Diagnostics.AddError("Multiple workspaces matched exact_name", fmt.Sprintf("Found %d workspaces named %q; look up by id instead.", len(matches), exactName))
			return
		}
		remote = &matches[0]
	}

	out := workspaceDataSourceModel{
		ID:        types.StringValue(remote.ID),
		ExactName: cfg.ExactName,
		Name:      types.StringValue(remote.Name),
		ScopeName: types.StringValue(remote.ScopeName),
		IsDefault: types.BoolValue(remote.IsDefault),
		Status:    types.StringValue(remote.Status),
		TSGID:     types.StringValue(remote.TSGID),
		CreatedAt: types.StringValue(remote.CreatedAt),
		CreatedBy: types.StringValue(remote.CreatedBy),
	}
	if remote.Description != nil && *remote.Description != "" {
		out.Description = types.StringValue(*remote.Description)
	} else {
		out.Description = types.StringNull()
	}
	if remote.UpdatedAt != nil && *remote.UpdatedAt != "" {
		out.UpdatedAt = types.StringValue(*remote.UpdatedAt)
	} else {
		out.UpdatedAt = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, out)...)
}

type workspacesDataSource struct {
	client *Client
}

type workspacesDataSourceModel struct {
	Limit      types.Int64  `tfsdk:"limit"`
	Offset     types.Int64  `tfsdk:"offset"`
	Name       types.String `tfsdk:"name"`
	ExactName  types.String `tfsdk:"exact_name"`
	Items      types.List   `tfsdk:"items"`
	TotalCount types.Int64  `tfsdk:"total_count"`
}

func workspaceSummaryAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":          types.StringType,
		"name":        types.StringType,
		"description": types.StringType,
		"scope_name":  types.StringType,
		"is_default":  types.BoolType,
		"status":      types.StringType,
		"tsg_id":      types.StringType,
		"created_at":  types.StringType,
		"updated_at":  types.StringType,
		"created_by":  types.StringType,
	}
}

func workspaceSummarySchemaAttrs() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, Description: "Workspace UUID."},
		"name":        schema.StringAttribute{Computed: true, Description: "Workspace display name."},
		"description": schema.StringAttribute{Computed: true, Description: "Workspace description, or null when unset."},
		"scope_name":  schema.StringAttribute{Computed: true, Description: "SCM IAM scope name."},
		"is_default":  schema.BoolAttribute{Computed: true, Description: "Whether this is the tenant default workspace."},
		"status":      schema.StringAttribute{Computed: true, Description: "Remote workspace status."},
		"tsg_id":      schema.StringAttribute{Computed: true, Description: "Tenant Service Group ID."},
		"created_at":  schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
		"updated_at":  schema.StringAttribute{Computed: true, Description: "Last update timestamp, or null when never updated."},
		"created_by":  schema.StringAttribute{Computed: true, Description: "Creator identifier."},
	}
}

func (d *workspacesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspaces"
}

func (d *workspacesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists Prisma AIRS workspaces from the AIRS Workspace Service (/airs/workspace/v1) with optional pagination and name filters.",
		Attributes: map[string]schema.Attribute{
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "Maximum number of workspaces to return (1-100; omitted uses service default).",
				Validators:  []validator.Int64{int64validator.Between(1, 100)},
			},
			"offset": schema.Int64Attribute{
				Optional:    true,
				Description: "Zero-based pagination offset.",
				Validators:  []validator.Int64{int64validator.AtLeast(0)},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "Optional case-insensitive substring filter on workspace name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"exact_name": schema.StringAttribute{
				Optional:    true,
				Description: "Optional exact workspace name filter.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Safe metadata for the returned workspaces.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: workspaceSummarySchemaAttrs(),
				},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Total number of matching workspaces reported by the AIRS Workspace Service.",
			},
		},
	}
}

func (d *workspacesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, diags := product.Client[*Client](req.ProviderData, "platform", "Platform & Workspaces")
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *workspacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var cfg workspacesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := gw.WorkspaceServiceListOptions{}
	if !cfg.Limit.IsNull() && !cfg.Limit.IsUnknown() {
		opts.Limit = int(cfg.Limit.ValueInt64())
	}
	if !cfg.Offset.IsNull() && !cfg.Offset.IsUnknown() {
		opts.Offset = int(cfg.Offset.ValueInt64())
	}
	if !cfg.Name.IsNull() && !cfg.Name.IsUnknown() {
		opts.Name = cfg.Name.ValueString()
	}
	if !cfg.ExactName.IsNull() && !cfg.ExactName.IsUnknown() {
		opts.ExactName = cfg.ExactName.ValueString()
	}

	page, err := d.client.Workspaces.List(ctx, opts)
	if err != nil {
		resp.Diagnostics.AddError("Workspace listing failed", platformError(err))
		return
	}

	attrTypes := workspaceSummaryAttrTypes()
	elems := make([]attr.Value, 0, len(page.Workspaces))
	for _, ws := range page.Workspaces {
		desc := types.StringNull()
		if ws.Description != nil && *ws.Description != "" {
			desc = types.StringValue(*ws.Description)
		}
		updatedAt := types.StringNull()
		if ws.UpdatedAt != nil && *ws.UpdatedAt != "" {
			updatedAt = types.StringValue(*ws.UpdatedAt)
		}
		obj, diags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"id":          types.StringValue(ws.ID),
			"name":        types.StringValue(ws.Name),
			"description": desc,
			"scope_name":  types.StringValue(ws.ScopeName),
			"is_default":  types.BoolValue(ws.IsDefault),
			"status":      types.StringValue(ws.Status),
			"tsg_id":      types.StringValue(ws.TSGID),
			"created_at":  types.StringValue(ws.CreatedAt),
			"updated_at":  updatedAt,
			"created_by":  types.StringValue(ws.CreatedBy),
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
	cfg.TotalCount = types.Int64Value(int64(page.TotalCount))
	resp.Diagnostics.Append(resp.State.Set(ctx, cfg)...)
}
