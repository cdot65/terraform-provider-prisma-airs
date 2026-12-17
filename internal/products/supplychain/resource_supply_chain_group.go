package supplychain

import (
	"context"
	"sort"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	msschema "github.com/cdot65/prisma-airs-go/aisec/modelsecurity/schema"
	"github.com/cdot65/prisma-airs-provider/internal/tfutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &supplyChainGroupResource{}
	_ resource.ResourceWithConfigure      = &supplyChainGroupResource{}
	_ resource.ResourceWithImportState    = &supplyChainGroupResource{}
	_ resource.ResourceWithValidateConfig = &supplyChainGroupResource{}
)

// NewSupplyChainGroupResource registers prisma-airs_supply_chain_group.
func NewSupplyChainGroupResource() resource.Resource {
	return &supplyChainGroupResource{}
}

type supplyChainGroupResource struct {
	client *modelsecurity.Client
}

type SupplyChainModelChildInput struct {
	SourceType types.String `tfsdk:"source_type"`
}

type SupplyChainSkillChildInput struct {
	SourceType types.String `tfsdk:"source_type"`
}

type SupplyChainArtifactChildOutput struct {
	ArtifactSgUUID   types.String `tfsdk:"artifact_sg_uuid"`
	ArtifactType     types.String `tfsdk:"artifact_type"`
	SourceType       types.String `tfsdk:"source_type"`
	State            types.String `tfsdk:"state"`
	EnabledRuleCount types.Int64  `tfsdk:"enabled_rule_count"`
	Version          types.Int64  `tfsdk:"version"`
}

type SupplyChainGroupResourceModel struct {
	ID                     types.String                 `tfsdk:"id"`
	UUID                   types.String                 `tfsdk:"uuid"`
	TSGID                  types.String                 `tfsdk:"tsg_id"`
	Name                   types.String                 `tfsdk:"name"`
	Description            types.String                 `tfsdk:"description"`
	State                  types.String                 `tfsdk:"state"`
	Version                types.Int64                  `tfsdk:"version"`
	CreatedAt              types.String                 `tfsdk:"created_at"`
	UpdatedAt              types.String                 `tfsdk:"updated_at"`
	ArtifactSecurityGroups types.List                   `tfsdk:"artifact_security_groups"`
	ModelSecurityGroup     []SupplyChainModelChildInput `tfsdk:"model_security_group"`
	SkillSecurityGroup     []SupplyChainSkillChildInput `tfsdk:"skill_security_group"`
}

func artifactChildObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"artifact_sg_uuid":   types.StringType,
			"artifact_type":      types.StringType,
			"source_type":        types.StringType,
			"state":              types.StringType,
			"enabled_rule_count": types.Int64Type,
			"version":            types.Int64Type,
		},
	}
}

func (r *supplyChainGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_group"
}

func (r *supplyChainGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a unified Supply Chain Security Group (SCSG) governing Model and/or Agent Skill artifact child security groups.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Terraform resource ID (same as uuid).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"uuid": schema.StringAttribute{
				Computed:      true,
				Description:   "Supply chain security group UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"tsg_id": schema.StringAttribute{
				Computed:      true,
				Description:   "Tenant Service Group ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the supply chain security group.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "Description of the supply chain security group.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "Lifecycle state of the group (PENDING, ACTIVE).",
			},
			"version": schema.Int64Attribute{
				Computed:    true,
				Description: "Server revision number of the group.",
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "Last update timestamp.",
			},
			"artifact_security_groups": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Server summary of child MODEL and SKILL security groups belonging to this supply chain security group.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"artifact_sg_uuid": schema.StringAttribute{
							Computed:    true,
							Description: "Child artifact security group UUID.",
						},
						"artifact_type": schema.StringAttribute{
							Computed:    true,
							Description: "Artifact family (MODEL or SKILL).",
						},
						"source_type": schema.StringAttribute{
							Computed:    true,
							Description: "Source type for the child security group.",
						},
						"state": schema.StringAttribute{
							Computed:    true,
							Description: "Child security group state.",
						},
						"enabled_rule_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of active rules on this child group.",
						},
						"version": schema.Int64Attribute{
							Computed:    true,
							Description: "Child security group version.",
						},
					},
				},
			},
		},
		Blocks: map[string]schema.Block{
			"model_security_group": schema.SetNestedBlock{
				Description: "MODEL artifact child security groups to attach to this supply chain security group. At least one model_security_group or skill_security_group block is required.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"source_type": schema.StringAttribute{
							Required:    true,
							Description: "Model source type (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL).",
							Validators:  []validator.String{stringvalidator.OneOf(validModelSourceTypes...)},
						},
					},
				},
			},
			"skill_security_group": schema.ListNestedBlock{
				Description: "SKILL artifact child security group to attach to this supply chain security group (at most one). At least one model_security_group or skill_security_group block is required.",
				Validators:  []validator.List{listvalidator.SizeAtMost(1)},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"source_type": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Default:     stringdefault.StaticString("LOCAL"),
							Description: "Skill source type; the service always persists LOCAL.",
							Validators:  []validator.String{stringvalidator.OneOf("LOCAL")},
						},
					},
				},
			},
		},
	}
}

func (r *supplyChainGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *supplyChainGroupResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var models types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("model_security_group"), &models)...)
	var skills types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("skill_security_group"), &skills)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if models.IsUnknown() || skills.IsUnknown() {
		return
	}
	if len(models.Elements()) == 0 && len(skills.Elements()) == 0 {
		resp.Diagnostics.AddError(
			"At least one child security group is required",
			"Configure at least one model_security_group or skill_security_group block on prisma-airs_supply_chain_group.",
		)
	}
}

func (r *supplyChainGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SupplyChainGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	desc := plan.Description.ValueString()
	createReq := msschema.SupplyChainSecurityGroupCreateRequest{
		Name:        plan.Name.ValueString(),
		Description: &desc,
	}
	if len(plan.ModelSecurityGroup) > 0 {
		sorted := make([]string, 0, len(plan.ModelSecurityGroup))
		for _, m := range plan.ModelSecurityGroup {
			sorted = append(sorted, m.SourceType.ValueString())
		}
		sort.Strings(sorted)
		children := make([]msschema.ArtifactSecurityGroupCreateRequest, 0, len(sorted))
		for _, st := range sorted {
			children = append(children, msschema.ArtifactSecurityGroupCreateRequest{
				SourceType: msschema.SourceType(st),
			})
		}
		createReq.ModelSecurityGroups = aisec.Value(children)
	}
	if len(plan.SkillSecurityGroup) > 0 {
		children := make([]msschema.ArtifactSecurityGroupCreateRequest, 0, len(plan.SkillSecurityGroup))
		for _, s := range plan.SkillSecurityGroup {
			st := s.SourceType.ValueString()
			if st == "" {
				st = string(msschema.SourceTypeLocal)
			}
			children = append(children, msschema.ArtifactSecurityGroupCreateRequest{
				SourceType: msschema.SourceType(st),
			})
		}
		createReq.SkillSecurityGroups = aisec.Value(children)
	}

	group, err := r.client.SupplyChainGroups.Create(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create supply chain security group", modelSecError(err))
		return
	}

	mapSupplyChainGroupToState(ctx, group, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *supplyChainGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SupplyChainGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	group, err := r.client.SupplyChainGroups.Get(ctx, state.UUID.ValueString())
	if err != nil {
		if tfutil.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read supply chain security group", modelSecError(err))
		return
	}
	if group.IsTombstone {
		resp.State.RemoveResource(ctx)
		return
	}

	mapSupplyChainGroupToState(ctx, group, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *supplyChainGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SupplyChainGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	patch, hasChanges, diags := buildSupplyChainGroupPatch(ctx, plan, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if hasChanges {
		if _, err := r.client.SupplyChainGroups.Update(ctx, state.UUID.ValueString(), patch); err != nil {
			resp.Diagnostics.AddError("Failed to update supply chain security group", modelSecError(err))
			return
		}
	}

	group, err := r.client.SupplyChainGroups.Get(ctx, state.UUID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read updated supply chain security group", modelSecError(err))
		return
	}
	if group.IsTombstone {
		resp.Diagnostics.AddError("Supply chain security group was deleted", "The updated supply chain security group is tombstoned remotely.")
		return
	}
	mapSupplyChainGroupToState(ctx, group, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *supplyChainGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SupplyChainGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.SupplyChainGroups.Delete(ctx, state.UUID.ValueString())
	tfutil.FinishDelete(ctx, modelSecSafeError(err), "supply chain security group", func(ctx context.Context) (bool, error) {
		group, getErr := r.client.SupplyChainGroups.Get(ctx, state.UUID.ValueString())
		if tfutil.IsNotFound(getErr) {
			return true, nil
		}
		return getErr == nil && group.IsTombstone, modelSecSafeError(getErr)
	}, &resp.Diagnostics)
}

func (r *supplyChainGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !aisec.IsValidUUID(req.ID) {
		resp.Diagnostics.AddError("Invalid supply chain security group ID", "Supply a valid UUID when importing prisma-airs_supply_chain_group.")
		return
	}

	group, err := r.client.SupplyChainGroups.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import supply chain security group", modelSecError(err))
		return
	}
	if group.IsTombstone {
		resp.Diagnostics.AddError("Supply chain security group is deleted", "A tombstoned supply chain security group cannot be imported.")
		return
	}

	var state SupplyChainGroupResourceModel
	mapSupplyChainGroupToState(ctx, group, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func buildSupplyChainGroupPatch(ctx context.Context, plan, state SupplyChainGroupResourceModel) (msschema.SupplyChainSecurityGroupPatchRequest, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	var patch msschema.SupplyChainSecurityGroupPatchRequest
	changed := false

	if plan.Name.ValueString() != state.Name.ValueString() {
		patch.Name = aisec.Value(plan.Name.ValueString())
		changed = true
	}
	if plan.Description.ValueString() != state.Description.ValueString() {
		patch.Description = aisec.Value(plan.Description.ValueString())
		changed = true
	}

	var existingChildren []SupplyChainArtifactChildOutput
	if !state.ArtifactSecurityGroups.IsNull() && !state.ArtifactSecurityGroups.IsUnknown() {
		diags.Append(state.ArtifactSecurityGroups.ElementsAs(ctx, &existingChildren, false)...)
		if diags.HasError() {
			return patch, false, diags
		}
	}

	existingModelBySource := map[string]string{}
	existingSkillUUIDs := []string{}
	for _, child := range existingChildren {
		switch child.ArtifactType.ValueString() {
		case string(msschema.SupplyChainArtifactTypeModel):
			existingModelBySource[child.SourceType.ValueString()] = child.ArtifactSgUUID.ValueString()
		case string(msschema.SupplyChainArtifactTypeSkill):
			existingSkillUUIDs = append(existingSkillUUIDs, child.ArtifactSgUUID.ValueString())
		}
	}

	desiredModels := map[string]bool{}
	for _, m := range plan.ModelSecurityGroup {
		desiredModels[m.SourceType.ValueString()] = true
	}

	// Emit CREATE operations before DELETE operations so swapping the final
	// child artifact security group never transiently leaves the SCSG empty.
	var creates, deletes []msschema.ScsgArtifactOperation

	addModelSources := []string{}
	for st := range desiredModels {
		if _, ok := existingModelBySource[st]; !ok {
			addModelSources = append(addModelSources, st)
		}
	}
	sort.Strings(addModelSources)
	for _, st := range addModelSources {
		creates = append(creates, msschema.ScsgArtifactOperation{
			Operation:    msschema.ScsgOperationTypeCreate,
			ArtifactType: msschema.ScsgOperationArtifactTypeModel,
			Payload: aisec.Value(msschema.ArtifactSecurityGroupCreateRequest{
				SourceType: msschema.SourceType(st),
			}),
		})
	}

	if len(plan.SkillSecurityGroup) > 0 && len(existingSkillUUIDs) == 0 {
		st := plan.SkillSecurityGroup[0].SourceType.ValueString()
		if st == "" {
			st = string(msschema.SourceTypeLocal)
		}
		creates = append(creates, msschema.ScsgArtifactOperation{
			Operation:    msschema.ScsgOperationTypeCreate,
			ArtifactType: msschema.ScsgOperationArtifactTypeSkill,
			Payload: aisec.Value(msschema.ArtifactSecurityGroupCreateRequest{
				SourceType: msschema.SourceType(st),
			}),
		})
	}

	removeModelSources := []string{}
	for st := range existingModelBySource {
		if !desiredModels[st] {
			removeModelSources = append(removeModelSources, st)
		}
	}
	sort.Strings(removeModelSources)
	for _, st := range removeModelSources {
		deletes = append(deletes, msschema.ScsgArtifactOperation{
			Operation:      msschema.ScsgOperationTypeDelete,
			ArtifactType:   msschema.ScsgOperationArtifactTypeModel,
			ArtifactSgUUID: aisec.Value(existingModelBySource[st]),
		})
	}

	if len(plan.SkillSecurityGroup) == 0 && len(existingSkillUUIDs) > 0 {
		sort.Strings(existingSkillUUIDs)
		for _, uid := range existingSkillUUIDs {
			deletes = append(deletes, msschema.ScsgArtifactOperation{
				Operation:      msschema.ScsgOperationTypeDelete,
				ArtifactType:   msschema.ScsgOperationArtifactTypeSkill,
				ArtifactSgUUID: aisec.Value(uid),
			})
		}
	}

	ops := append(creates, deletes...)
	if len(ops) > 0 {
		patch.Operations = aisec.Value(ops)
		changed = true
	}
	return patch, changed, diags
}

func mapSupplyChainGroupToState(ctx context.Context, group *msschema.SupplyChainSecurityGroupResponse, state *SupplyChainGroupResourceModel, diags *diag.Diagnostics) {
	state.ID = types.StringValue(group.UUID)
	state.UUID = types.StringValue(group.UUID)
	state.TSGID = types.StringValue(group.TSGID)
	state.Name = types.StringValue(group.Name)
	state.Description = types.StringValue(group.Description)
	state.State = types.StringValue(string(group.State))
	state.Version = types.Int64Value(group.Version)
	state.CreatedAt = types.StringValue(group.CreatedAt)
	state.UpdatedAt = types.StringValue(group.UpdatedAt)

	models := []SupplyChainModelChildInput{}
	skills := []SupplyChainSkillChildInput{}
	children := []SupplyChainArtifactChildOutput{}

	if group.ModelSecurityGroups != nil {
		for _, item := range *group.ModelSecurityGroups {
			stVal := types.StringNull()
			if st, ok := item.SourceType.Get(); ok && st != "" {
				stVal = types.StringValue(string(st))
				models = append(models, SupplyChainModelChildInput{SourceType: stVal})
			}
			children = append(children, SupplyChainArtifactChildOutput{
				ArtifactSgUUID:   types.StringValue(item.ArtifactSgUUID),
				ArtifactType:     types.StringValue(string(item.ArtifactType)),
				SourceType:       stVal,
				State:            types.StringValue(string(item.State)),
				EnabledRuleCount: types.Int64Value(item.EnabledRuleCount),
				Version:          types.Int64Value(item.Version),
			})
		}
	}
	if group.SkillSecurityGroups != nil {
		for _, item := range *group.SkillSecurityGroups {
			stVal := types.StringValue(string(msschema.SourceTypeLocal))
			if st, ok := item.SourceType.Get(); ok && st != "" {
				stVal = types.StringValue(string(st))
			}
			skills = append(skills, SupplyChainSkillChildInput{SourceType: stVal})
			children = append(children, SupplyChainArtifactChildOutput{
				ArtifactSgUUID:   types.StringValue(item.ArtifactSgUUID),
				ArtifactType:     types.StringValue(string(item.ArtifactType)),
				SourceType:       stVal,
				State:            types.StringValue(string(item.State)),
				EnabledRuleCount: types.Int64Value(item.EnabledRuleCount),
				Version:          types.Int64Value(item.Version),
			})
		}
	}

	sort.Slice(models, func(i, j int) bool {
		return models[i].SourceType.ValueString() < models[j].SourceType.ValueString()
	})
	sort.Slice(children, func(i, j int) bool {
		if children[i].ArtifactType.ValueString() != children[j].ArtifactType.ValueString() {
			return children[i].ArtifactType.ValueString() < children[j].ArtifactType.ValueString()
		}
		if children[i].SourceType.ValueString() != children[j].SourceType.ValueString() {
			return children[i].SourceType.ValueString() < children[j].SourceType.ValueString()
		}
		return children[i].ArtifactSgUUID.ValueString() < children[j].ArtifactSgUUID.ValueString()
	})

	state.ModelSecurityGroup = models
	state.SkillSecurityGroup = skills
	listVal, d := types.ListValueFrom(ctx, artifactChildObjectType(), children)
	diags.Append(d...)
	state.ArtifactSecurityGroups = listVal
}
