package supplychain

import (
	"context"
	"strings"

	"github.com/cdot65/prisma-airs-provider/internal/tfutil"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	msschema "github.com/cdot65/prisma-airs-go/aisec/modelsecurity/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const legacyModelSecurityGroupDeprecation = "Use prisma-airs_supply_chain_model_security_group instead to distinguish Model Security groups from unified Supply Chain Security Groups (prisma-airs_supply_chain_group). Existing state migrates in place with a moved {} block and zero remote changes."

var (
	_ resource.Resource                = &modelSecurityGroupResource{}
	_ resource.ResourceWithImportState = &modelSecurityGroupResource{}
	_ resource.Resource                = &supplyChainModelSecurityGroupResource{}
	_ resource.ResourceWithImportState = &supplyChainModelSecurityGroupResource{}
	_ resource.ResourceWithMoveState   = &supplyChainModelSecurityGroupResource{}
)

// NewModelSecurityGroupResource registers the legacy Model Security group name
// (prisma-airs_supply_chain_security_group) with a deprecation warning while
// keeping existing state and configurations 100% functional.
func NewModelSecurityGroupResource() resource.Resource {
	return &modelSecurityGroupResource{deprecated: true}
}

// NewSupplyChainModelSecurityGroupResource registers the delineated Model Security
// group resource (prisma-airs_supply_chain_model_security_group) with MoveState
// support from prisma-airs_supply_chain_security_group.
func NewSupplyChainModelSecurityGroupResource() resource.Resource {
	return &supplyChainModelSecurityGroupResource{
		modelSecurityGroupResource: &modelSecurityGroupResource{deprecated: false},
	}
}

type modelSecurityGroupResource struct {
	client     *modelsecurity.Client
	deprecated bool
}

type supplyChainModelSecurityGroupResource struct {
	*modelSecurityGroupResource
}

type ModelSecurityGroupResourceModel struct {
	ID          types.String `tfsdk:"id"`
	UUID        types.String `tfsdk:"uuid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	SourceType  types.String `tfsdk:"source_type"`
	State       types.String `tfsdk:"state"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (r *modelSecurityGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_security_group"
}

func (r *supplyChainModelSecurityGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_model_security_group"
}

func modelSecurityGroupSchemaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:    true,
			Description: "Terraform resource ID (same as uuid).",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"uuid": schema.StringAttribute{
			Computed:    true,
			Description: "The unique identifier of the security group.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:    true,
			Description: "Name of the security group.",
		},
		"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), Description: "Description of the security group."},
		"source_type": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Source type (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL).",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier.RequiresReplace(),
			},
		},
		"state": schema.StringAttribute{
			Computed:    true,
			Description: "Group state (PENDING, ACTIVE).",
		},
		"created_at": schema.StringAttribute{
			Computed:    true,
			Description: "Creation timestamp.",
		},
		"updated_at": schema.StringAttribute{
			Computed:    true,
			Description: "Last update timestamp.",
		},
	}
}

func (r *modelSecurityGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := schema.Schema{
		Description: "Manages a Model Security group.",
		Attributes:  modelSecurityGroupSchemaAttributes(),
	}
	if r.deprecated {
		s.DeprecationMessage = legacyModelSecurityGroupDeprecation
	}
	resp.Schema = s
}

func (r *supplyChainModelSecurityGroupResource) MoveState(_ context.Context) []resource.StateMover {
	sourceSchema := &schema.Schema{
		Attributes: modelSecurityGroupSchemaAttributes(),
	}
	return []resource.StateMover{
		{
			SourceSchema: sourceSchema,
			StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
				if req.SourceTypeName != "prisma-airs_supply_chain_security_group" {
					return
				}
				if req.SourceSchemaVersion != 0 {
					return
				}
				if !strings.HasSuffix(req.SourceProviderAddress, "/prisma-airs") {
					return
				}
				if req.SourceState == nil {
					resp.Diagnostics.AddError("Unable to read source security group state", "Source prisma-airs_supply_chain_security_group state could not be decoded for MoveState.")
					return
				}
				var src ModelSecurityGroupResourceModel
				resp.Diagnostics.Append(req.SourceState.Get(ctx, &src)...)
				if resp.Diagnostics.HasError() {
					return
				}
				resp.Diagnostics.Append(resp.TargetState.Set(ctx, &src)...)
			},
		},
	}
}

func (r *modelSecurityGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, diags := getModelSecClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.client = client
}

func (r *modelSecurityGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ModelSecurityGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := modelsecurity.ModelSecurityGroupCreateRequest{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
	}
	if !plan.SourceType.IsNull() && !plan.SourceType.IsUnknown() {
		createReq.SourceType = modelsecurity.SourceType(plan.SourceType.ValueString())
	}

	group, err := r.client.SecurityGroups.Create(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create model security group", modelSecError(err))
		return
	}

	mapSecurityGroupToState(group, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *modelSecurityGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ModelSecurityGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	group, err := r.client.SecurityGroups.Get(ctx, state.UUID.ValueString())
	if err != nil {
		if tfutil.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read model security group", modelSecError(err))
		return
	}

	if group.IsTombstone {
		resp.State.RemoveResource(ctx)
		return
	}

	mapSecurityGroupToState(group, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *modelSecurityGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ModelSecurityGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state ModelSecurityGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := msschema.ModelSecurityGroupUpdateRequest{
		Name:        aisec.Value(plan.Name.ValueString()),
		Description: aisec.Value(plan.Description.ValueString()),
	}

	_, err := r.client.SecurityGroups.UpdateFields(ctx, state.UUID.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update model security group", modelSecError(err))
		return
	}

	group, err := r.client.SecurityGroups.Get(ctx, state.UUID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read updated security group", modelSecError(err))
		return
	}
	mapSecurityGroupToState(group, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *modelSecurityGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ModelSecurityGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.SecurityGroups.Delete(ctx, state.UUID.ValueString())
	tfutil.FinishDelete(ctx, modelSecSafeError(err), "model security group", func(ctx context.Context) (bool, error) {
		group, getErr := r.client.SecurityGroups.Get(ctx, state.UUID.ValueString())
		if tfutil.IsNotFound(getErr) {
			return true, nil
		}
		return getErr == nil && group.IsTombstone, modelSecSafeError(getErr)
	}, &resp.Diagnostics)
}

func (r *modelSecurityGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	uuid := req.ID

	group, err := r.client.SecurityGroups.Get(ctx, uuid)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import security group", modelSecError(err))
		return
	}

	if group.IsTombstone {
		resp.Diagnostics.AddError("Group is deleted", "A tombstoned security group cannot be imported.")
		return
	}
	var state ModelSecurityGroupResourceModel
	mapSecurityGroupToState(group, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func mapSecurityGroupToState(group *modelsecurity.ModelSecurityGroupResponse, state *ModelSecurityGroupResourceModel) {
	state.ID = types.StringValue(group.UUID)
	state.UUID = types.StringValue(group.UUID)
	state.Name = types.StringValue(group.Name)
	state.Description = types.StringValue(group.Description)
	state.SourceType = types.StringValue(string(group.SourceType))
	state.State = types.StringValue(string(group.State))
	state.CreatedAt = types.StringValue(group.CreatedAt)
	state.UpdatedAt = types.StringValue(group.UpdatedAt)
}
