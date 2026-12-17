package gateway

import (
	"context"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec"
	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/cdot65/prisma-airs-provider/internal/tfutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure     = &egressAllowlistResource{}
	_ resource.ResourceWithImportState   = &egressAllowlistResource{}
	_ datasource.DataSourceWithConfigure = &egressAllowlistsDataSource{}
)

type egressAllowlistResource struct {
	client *client
}

type egressAllowlistModel struct {
	ID             types.String `tfsdk:"id"`
	OrganisationID types.String `tfsdk:"organisation_id"`
	Domain         types.String `tfsdk:"domain"`
	Description    types.String `tfsdk:"description"`
	Status         types.String `tfsdk:"status"`
	CreatedBy      types.String `tfsdk:"created_by"`
	CreatedAt      types.String `tfsdk:"created_at"`
	LastUpdatedAt  types.String `tfsdk:"last_updated_at"`
}

func (r *egressAllowlistResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gateway_egress_allowlist"
}

func (r *egressAllowlistResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = rschema.Schema{
		Description: "Manages an organisation-wide AI Gateway egress domain allowlist entry (/egress-allowlist on the admin plane). Removing a configured description clears it remotely via PUT with null.",
		Attributes: map[string]rschema.Attribute{
			"id": rschema.StringAttribute{
				Computed:      true,
				Description:   "Egress allowlist entry UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organisation_id": rschema.StringAttribute{
				Computed:      true,
				Description:   "Internal organisation UUID owning this entry.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain": rschema.StringAttribute{
				Required:    true,
				Description: "Allowed egress domain or wildcard pattern (1-255 characters).",
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 255)},
			},
			"description": rschema.StringAttribute{
				Optional:    true,
				Description: "Optional description (up to 500 characters). Removing a previously configured value clears it remotely via PUT with null.",
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 500)},
			},
			"status": rschema.StringAttribute{
				Computed:    true,
				Description: "Remote lifecycle status.",
			},
			"created_by": rschema.StringAttribute{
				Computed:      true,
				Description:   "Creator identifier.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": rschema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"last_updated_at": rschema.StringAttribute{
				Computed:    true,
				Description: "Last remote update timestamp.",
			},
		},
	}
}

func (r *egressAllowlistResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, d := product.Client[*client](req.ProviderData, "gateway", "AI Gateway")
	resp.Diagnostics.Append(d...)
	r.client = c
}

func mapEgressAllowlist(remote *gw.EgressAllowlistEntry) egressAllowlistModel {
	m := egressAllowlistModel{
		ID:             types.StringValue(remote.ID),
		OrganisationID: stringOrNull(remote.OrganisationID),
		Domain:         types.StringValue(remote.Domain),
		Status:         stringOrNull(remote.Status),
		CreatedBy:      stringOrNull(remote.CreatedBy),
		CreatedAt:      stringOrNull(remote.CreatedAt),
		LastUpdatedAt:  stringOrNull(remote.LastUpdatedAt),
	}
	if remote.Description != nil && *remote.Description != "" {
		m.Description = types.StringValue(*remote.Description)
	} else {
		m.Description = types.StringNull()
	}
	return m
}

func stringOrNull(v string) types.String {
	if v == "" {
		return types.StringNull()
	}
	return types.StringValue(v)
}

func (r *egressAllowlistResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var plan egressAllowlistModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	createReq := gw.CreateEgressAllowlistRequest{Domain: plan.Domain.ValueString()}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		createReq.Description = aisec.Value(plan.Description.ValueString())
	}
	created, err := r.client.sdk.EgressAllowlist.Create(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create Gateway egress allowlist entry", gatewayError(err))
		return
	}
	if created.ID == "" {
		resp.Diagnostics.AddError("Missing Gateway egress allowlist identifier", "The create response omitted an entry UUID; verify remote state before retrying.")
		return
	}
	checkpoint := egressAllowlistModel{
		ID:             types.StringValue(created.ID),
		Domain:         plan.Domain,
		Description:    plan.Description,
		OrganisationID: types.StringNull(),
		Status:         types.StringNull(),
		CreatedBy:      types.StringNull(),
		CreatedAt:      types.StringNull(),
		LastUpdatedAt:  types.StringNull(),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, checkpoint)...)
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.sdk.EgressAllowlist.Get(ctx, created.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read created Gateway egress allowlist entry", gatewayError(err)+" The created entry UUID has been saved to state.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, mapEgressAllowlist(remote))...)
}

func (r *egressAllowlistResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var state egressAllowlistModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	remote, err := r.client.sdk.EgressAllowlist.Get(ctx, state.ID.ValueString())
	if tfutil.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Failed to read Gateway egress allowlist entry", gatewayError(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, mapEgressAllowlist(remote))...)
}

func (r *egressAllowlistResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var plan, state egressAllowlistModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	updReq := gw.UpdateEgressAllowlistRequest{
		Domain: aisec.Value(plan.Domain.ValueString()),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		updReq.Description = aisec.Value(plan.Description.ValueString())
	} else if !state.Description.IsNull() {
		updReq.Description = aisec.Null[string]()
	}
	if _, err := r.client.sdk.EgressAllowlist.Update(ctx, state.ID.ValueString(), updReq); err != nil {
		resp.Diagnostics.AddError("Failed to update Gateway egress allowlist entry", gatewayError(err))
		return
	}
	remote, err := r.client.sdk.EgressAllowlist.Get(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read updated Gateway egress allowlist entry", gatewayError(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, mapEgressAllowlist(remote))...)
}

func (r *egressAllowlistResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var state egressAllowlistModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.ID.ValueString()
	_, err := r.client.sdk.EgressAllowlist.Delete(ctx, id)
	tfutil.FinishDelete(ctx, err, "Gateway egress allowlist entry", func(checkCtx context.Context) (bool, error) {
		_, getErr := r.client.sdk.EgressAllowlist.Get(checkCtx, id)
		if tfutil.IsNotFound(getErr) {
			return true, nil
		}
		return false, getErr
	}, &resp.Diagnostics)
}

func (r *egressAllowlistResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if !aisec.IsValidUUID(req.ID) {
		resp.Diagnostics.AddError("Invalid Gateway egress allowlist import ID", "Provide the entry UUID.")
		return
	}
	remote, err := r.client.sdk.EgressAllowlist.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import Gateway egress allowlist entry", gatewayError(err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, mapEgressAllowlist(remote))...)
}

type egressAllowlistsDataSource struct {
	client *client
}

type egressAllowlistsDataSourceModel struct {
	Search      types.String `tfsdk:"search"`
	PageSize    types.Int64  `tfsdk:"page_size"`
	CurrentPage types.Int64  `tfsdk:"current_page"`
	Items       types.List   `tfsdk:"items"`
	TotalCount  types.Int64  `tfsdk:"total_count"`
}

func egressAllowlistItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":              types.StringType,
		"organisation_id": types.StringType,
		"domain":          types.StringType,
		"description":     types.StringType,
		"status":          types.StringType,
		"created_by":      types.StringType,
		"created_at":      types.StringType,
		"last_updated_at": types.StringType,
	}
}

func (d *egressAllowlistsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gateway_egress_allowlists"
}

func (d *egressAllowlistsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		Description: "Lists organisation-wide AI Gateway egress domain allowlist entries (/egress-allowlist).",
		Attributes: map[string]dschema.Attribute{
			"search": dschema.StringAttribute{
				Optional:    true,
				Description: "Optional domain search filter (1-255 characters).",
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 255)},
			},
			"page_size": dschema.Int64Attribute{
				Optional:    true,
				Description: "Results per page (1-100; default 100).",
				Validators:  []validator.Int64{int64validator.Between(1, 100)},
			},
			"current_page": dschema.Int64Attribute{
				Optional:    true,
				Description: "One-based page index (default 1).",
				Validators:  []validator.Int64{int64validator.AtLeast(1)},
			},
			"items": dschema.ListNestedAttribute{
				Computed:    true,
				Description: "Returned egress allowlist entries.",
				NestedObject: dschema.NestedAttributeObject{
					Attributes: map[string]dschema.Attribute{
						"id":              dschema.StringAttribute{Computed: true, Description: "Entry UUID."},
						"organisation_id": dschema.StringAttribute{Computed: true, Description: "Organisation UUID."},
						"domain":          dschema.StringAttribute{Computed: true, Description: "Allowed egress domain."},
						"description":     dschema.StringAttribute{Computed: true, Description: "Entry description, or null."},
						"status":          dschema.StringAttribute{Computed: true, Description: "Remote lifecycle status."},
						"created_by":      dschema.StringAttribute{Computed: true, Description: "Creator identifier."},
						"created_at":      dschema.StringAttribute{Computed: true, Description: "Creation timestamp."},
						"last_updated_at": dschema.StringAttribute{Computed: true, Description: "Last update timestamp."},
					},
				},
			},
			"total_count": dschema.Int64Attribute{
				Computed:    true,
				Description: "Total matching entries reported by Gateway.",
			},
		},
	}
}

func (d *egressAllowlistsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ds := product.Client[*client](req.ProviderData, "gateway", "AI Gateway")
	resp.Diagnostics.Append(ds...)
	d.client = c
}

func (d *egressAllowlistsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var cfg egressAllowlistsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := gw.EgressAllowlistListOptions{}
	if !cfg.Search.IsNull() && !cfg.Search.IsUnknown() {
		s := cfg.Search.ValueString()
		opts.Search = &s
	}
	if !cfg.PageSize.IsNull() && !cfg.PageSize.IsUnknown() {
		ps := cfg.PageSize.ValueInt64()
		opts.PageSize = &ps
	}
	if !cfg.CurrentPage.IsNull() && !cfg.CurrentPage.IsUnknown() {
		cp := cfg.CurrentPage.ValueInt64() - 1
		opts.CurrentPage = &cp
	}

	page, err := d.client.sdk.EgressAllowlist.List(ctx, opts)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list Gateway egress allowlist entries", gatewayError(err))
		return
	}
	attrTypes := egressAllowlistItemAttrTypes()
	elems := make([]attr.Value, 0, len(page.Data))
	for _, entry := range page.Data {
		m := mapEgressAllowlist(&entry)
		obj, diags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"id":              m.ID,
			"organisation_id": m.OrganisationID,
			"domain":          m.Domain,
			"description":     m.Description,
			"status":          m.Status,
			"created_by":      m.CreatedBy,
			"created_at":      m.CreatedAt,
			"last_updated_at": m.LastUpdatedAt,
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
	total := page.Total
	if total == 0 && len(elems) > 0 {
		total = int64(len(elems))
	}
	cfg.TotalCount = types.Int64Value(total)
	resp.Diagnostics.Append(resp.State.Set(ctx, cfg)...)
}
