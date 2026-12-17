package supplychain

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	msschema "github.com/cdot65/prisma-airs-go/aisec/modelsecurity/schema"
	"github.com/cdot65/prisma-airs-provider/internal/tfutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const scsgRuleOriginalFieldsPrivateKey = "original_field_values"

var (
	_ resource.Resource                = &supplyChainGroupRuleResource{}
	_ resource.ResourceWithConfigure   = &supplyChainGroupRuleResource{}
	_ resource.ResourceWithImportState = &supplyChainGroupRuleResource{}
)

// NewSupplyChainGroupRuleResource registers prisma-airs_supply_chain_group_rule.
func NewSupplyChainGroupRuleResource() resource.Resource {
	return &supplyChainGroupRuleResource{}
}

type supplyChainGroupRuleResource struct {
	client *modelsecurity.Client
}

type SupplyChainGroupRuleResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	SupplyChainGroupUUID types.String `tfsdk:"supply_chain_group_uuid"`
	RuleInstanceUUID     types.String `tfsdk:"rule_instance_uuid"`
	State                types.String `tfsdk:"state"`
	FieldValues          types.Map    `tfsdk:"field_values"`
	OriginalState        types.String `tfsdk:"original_state"`
	ArtifactType         types.String `tfsdk:"artifact_type"`
	SecurityGroupUUID    types.String `tfsdk:"security_group_uuid"`
	SecurityRuleUUID     types.String `tfsdk:"security_rule_uuid"`
	CustomRuleUUID       types.String `tfsdk:"custom_rule_uuid"`
	RuleName             types.String `tfsdk:"rule_name"`
	TSGID                types.String `tfsdk:"tsg_id"`
	CreatedAt            types.String `tfsdk:"created_at"`
	UpdatedAt            types.String `tfsdk:"updated_at"`
}

func (r *supplyChainGroupRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_group_rule"
}

func (r *supplyChainGroupRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the policy state and optional field values of one rule instance within a Supply Chain Security Group (SCSG). Destroy restores the captured original_state because SCSG rule instances are owned by the group and have no delete endpoint.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Composite Terraform identity (<supply_chain_group_uuid>/<rule_instance_uuid>).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"supply_chain_group_uuid": schema.StringAttribute{
				Required:      true,
				Description:   "UUID of the parent Supply Chain Security Group.",
				Validators:    uuidValidators(),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"rule_instance_uuid": schema.StringAttribute{
				Required:      true,
				Description:   "UUID of the rule instance within the Supply Chain Security Group.",
				Validators:    uuidValidators(),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"state": schema.StringAttribute{
				Required:    true,
				Description: "Desired rule enforcement state (DISABLED, ALLOWING, BLOCKING).",
				Validators:  []validator.String{stringvalidator.OneOf(validRuleStates...)},
			},
			"field_values": schema.MapAttribute{
				Optional:    true,
				ElementType: types.ListType{ElemType: types.StringType},
				Description: "Optional custom rule field values keyed by field attribute name (for example approved_formats, approved_locations, approved_licenses, deny_orgs, denied_org_models, approved_org_models). Omitting this attribute leaves existing field values unmanaged.",
			},
			"original_state": schema.StringAttribute{
				Computed:      true,
				Description:   "Rule state captured when Terraform adopted this rule instance. Destroy restores this state.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"artifact_type": schema.StringAttribute{
				Computed:      true,
				Description:   "Artifact family governed by this rule instance (MODEL or SKILL).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"security_group_uuid": schema.StringAttribute{
				Computed:      true,
				Description:   "UUID of the child artifact security group owning this rule instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"security_rule_uuid": schema.StringAttribute{
				Computed:      true,
				Description:   "Catalog security rule UUID, when backed by a built-in rule.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"custom_rule_uuid": schema.StringAttribute{
				Computed:      true,
				Description:   "Custom rule UUID, when backed by a custom rule.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"rule_name": schema.StringAttribute{
				Computed:      true,
				Description:   "Display name of the underlying security rule, when reported.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"tsg_id": schema.StringAttribute{
				Computed:      true,
				Description:   "Tenant Service Group ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "Last modification timestamp.",
			},
		},
	}
}

func (r *supplyChainGroupRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *supplyChainGroupRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SupplyChainGroupRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scsgUUID := plan.SupplyChainGroupUUID.ValueString()
	riUUID := plan.RuleInstanceUUID.ValueString()

	existing, err := r.client.SupplyChainGroups.GetRuleInstance(ctx, scsgUUID, riUUID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read supply chain group rule instance before adoption", modelSecError(err))
		return
	}

	plan.ID = types.StringValue(scsgUUID + "/" + riUUID)
	plan.OriginalState = types.StringValue(string(existing.State))

	manageFields := !plan.FieldValues.IsNull() && !plan.FieldValues.IsUnknown()
	if manageFields && resp.Private != nil {
		baseline := map[string]any{}
		if existing.FieldValues != nil {
			baseline = *existing.FieldValues
		}
		if raw, mErr := json.Marshal(baseline); mErr == nil {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, scsgRuleOriginalFieldsPrivateKey, raw)...)
		}
	}

	patchItem, diags := buildRulePatchItem(ctx, plan.State.ValueString(), plan.FieldValues, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err = r.client.SupplyChainGroups.UpdateRuleInstances(ctx, scsgUUID, msschema.ScsgRuleInstancesBulkPatchRequest{
		RuleInstances: map[string]msschema.ScsgRuleInstancePatchItem{riUUID: patchItem},
	})
	if err != nil {
		if tfutil.OutcomeUnknown(err) {
			mapRuleInstanceToState(ctx, existing, scsgUUID, &plan, manageFields, &resp.Diagnostics)
			plan.OriginalState = types.StringValue(string(existing.State))
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		}
		resp.Diagnostics.AddError("Failed to configure supply chain group rule instance", modelSecError(err))
		return
	}

	current, err := r.client.SupplyChainGroups.GetRuleInstance(ctx, scsgUUID, riUUID)
	if err != nil {
		// Retain identity and original_state so Terraform can recover or restore.
		mapRuleInstanceToState(ctx, existing, scsgUUID, &plan, manageFields, &resp.Diagnostics)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError("Supply chain group rule updated; refresh failed", modelSecError(err))
		return
	}

	mapRuleInstanceToState(ctx, current, scsgUUID, &plan, manageFields, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *supplyChainGroupRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SupplyChainGroupRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scsgUUID := state.SupplyChainGroupUUID.ValueString()
	riUUID := state.RuleInstanceUUID.ValueString()
	originalState := state.OriginalState
	manageFields := !state.FieldValues.IsNull()

	current, err := r.client.SupplyChainGroups.GetRuleInstance(ctx, scsgUUID, riUUID)
	if err != nil {
		if tfutil.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read supply chain group rule instance", modelSecError(err))
		return
	}

	mapRuleInstanceToState(ctx, current, scsgUUID, &state, manageFields, &resp.Diagnostics)
	state.OriginalState = originalState
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *supplyChainGroupRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SupplyChainGroupRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scsgUUID := state.SupplyChainGroupUUID.ValueString()
	riUUID := state.RuleInstanceUUID.ValueString()
	clearFields := !state.FieldValues.IsNull() && plan.FieldValues.IsNull()
	manageFields := !plan.FieldValues.IsNull() && !plan.FieldValues.IsUnknown()

	patchItem, diags := buildRulePatchItem(ctx, plan.State.ValueString(), plan.FieldValues, clearFields)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.SupplyChainGroups.UpdateRuleInstances(ctx, scsgUUID, msschema.ScsgRuleInstancesBulkPatchRequest{
		RuleInstances: map[string]msschema.ScsgRuleInstancePatchItem{riUUID: patchItem},
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to update supply chain group rule instance", modelSecError(err))
		return
	}

	current, err := r.client.SupplyChainGroups.GetRuleInstance(ctx, scsgUUID, riUUID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to refresh updated supply chain group rule instance", modelSecError(err))
		return
	}

	plan.OriginalState = state.OriginalState
	mapRuleInstanceToState(ctx, current, scsgUUID, &plan, manageFields, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *supplyChainGroupRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SupplyChainGroupRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	original := state.OriginalState.ValueString()
	if original != "DISABLED" && original != "ALLOWING" && original != "BLOCKING" {
		resp.Diagnostics.AddError("Missing rule restoration state", "original_state must be DISABLED, ALLOWING, or BLOCKING for safe destroy.")
		return
	}

	scsgUUID := state.SupplyChainGroupUUID.ValueString()
	riUUID := state.RuleInstanceUUID.ValueString()

	patchItem := msschema.ScsgRuleInstancePatchItem{
		State: aisec.Value(msschema.RuleState(original)),
	}
	if req.Private != nil {
		if raw, d := req.Private.GetKey(ctx, scsgRuleOriginalFieldsPrivateKey); !d.HasError() && len(raw) > 0 {
			var baseline map[string]any
			if err := json.Unmarshal(raw, &baseline); err == nil {
				if len(baseline) == 0 {
					patchItem.FieldValues = aisec.Null[map[string]any]()
				} else {
					patchItem.FieldValues = aisec.Value(baseline)
				}
			}
		}
	}

	_, err := r.client.SupplyChainGroups.UpdateRuleInstances(ctx, scsgUUID, msschema.ScsgRuleInstancesBulkPatchRequest{
		RuleInstances: map[string]msschema.ScsgRuleInstancePatchItem{riUUID: patchItem},
	})
	if err != nil {
		if tfutil.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to restore supply chain group rule instance", modelSecError(err))
		return
	}

	current, err := r.client.SupplyChainGroups.GetRuleInstance(ctx, scsgUUID, riUUID)
	if err != nil {
		if tfutil.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to verify supply chain group rule restoration", modelSecError(err))
		return
	}
	if string(current.State) != original {
		resp.Diagnostics.AddError("Rule restoration not confirmed", fmt.Sprintf("Expected restored rule state %q, observed %q.", original, current.State))
	}
}

func (r *supplyChainGroupRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || !aisec.IsValidUUID(parts[0]) || !aisec.IsValidUUID(parts[1]) {
		resp.Diagnostics.AddError("Invalid import ID", "Use <supply_chain_group_uuid>/<rule_instance_uuid> with valid lowercase UUIDs.")
		return
	}
	scsgUUID, riUUID := parts[0], parts[1]

	current, err := r.client.SupplyChainGroups.GetRuleInstance(ctx, scsgUUID, riUUID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import supply chain group rule instance", modelSecError(err))
		return
	}

	state := SupplyChainGroupRuleResourceModel{
		OriginalState: types.StringValue(string(current.State)),
	}
	manageFields := current.FieldValues != nil && len(*current.FieldValues) > 0
	mapRuleInstanceToState(ctx, current, scsgUUID, &state, manageFields, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func buildRulePatchItem(ctx context.Context, desiredState string, fieldValues types.Map, clearFields bool) (msschema.ScsgRuleInstancePatchItem, diag.Diagnostics) {
	var diags diag.Diagnostics
	item := msschema.ScsgRuleInstancePatchItem{
		State: aisec.Value(msschema.RuleState(desiredState)),
	}
	if clearFields {
		item.FieldValues = aisec.Null[map[string]any]()
		return item, diags
	}
	if !fieldValues.IsNull() && !fieldValues.IsUnknown() {
		raw := map[string][]string{}
		diags.Append(fieldValues.ElementsAs(ctx, &raw, false)...)
		if diags.HasError() {
			return item, diags
		}
		mapped := make(map[string]any, len(raw))
		for k, vals := range raw {
			if vals == nil {
				vals = []string{}
			}
			mapped[k] = vals
		}
		item.FieldValues = aisec.Value(mapped)
	}
	return item, diags
}

func mapRuleInstanceToState(ctx context.Context, ri *msschema.ScsgRuleInstanceResponse, scsgUUID string, state *SupplyChainGroupRuleResourceModel, manageFields bool, diags *diag.Diagnostics) {
	state.ID = types.StringValue(scsgUUID + "/" + ri.UUID)
	state.SupplyChainGroupUUID = types.StringValue(scsgUUID)
	state.RuleInstanceUUID = types.StringValue(ri.UUID)
	state.State = types.StringValue(string(ri.State))
	state.ArtifactType = types.StringValue(string(ri.ArtifactType))
	state.SecurityGroupUUID = types.StringValue(ri.SecurityGroupUUID)
	state.TSGID = types.StringValue(ri.TSGID)
	state.CreatedAt = types.StringValue(ri.CreatedAt)
	state.UpdatedAt = types.StringValue(ri.UpdatedAt)

	if v, ok := ri.SecurityRuleUUID.Get(); ok && v != "" {
		state.SecurityRuleUUID = types.StringValue(v)
	} else {
		state.SecurityRuleUUID = types.StringNull()
	}
	if v, ok := ri.CustomRuleUUID.Get(); ok && v != "" {
		state.CustomRuleUUID = types.StringValue(v)
	} else {
		state.CustomRuleUUID = types.StringNull()
	}
	if embedded, ok := ri.Rule.Get(); ok && embedded.Name != "" {
		state.RuleName = types.StringValue(embedded.Name)
	} else {
		state.RuleName = types.StringNull()
	}

	if !manageFields {
		state.FieldValues = types.MapNull(types.ListType{ElemType: types.StringType})
		return
	}

	converted := map[string][]string{}
	if ri.FieldValues != nil {
		for k, rawVal := range *ri.FieldValues {
			switch typed := rawVal.(type) {
			case []string:
				converted[k] = typed
			case []any:
				strs := make([]string, 0, len(typed))
				for _, elem := range typed {
					strs = append(strs, fmt.Sprint(elem))
				}
				converted[k] = strs
			}
		}
	}
	mapVal, d := types.MapValueFrom(ctx, types.ListType{ElemType: types.StringType}, converted)
	diags.Append(d...)
	state.FieldValues = mapVal
}
