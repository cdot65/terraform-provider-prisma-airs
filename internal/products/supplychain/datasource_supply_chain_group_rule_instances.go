package supplychain

import (
	"context"
	"fmt"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &supplyChainGroupRuleInstancesDataSource{}
	_ datasource.DataSourceWithConfigure = &supplyChainGroupRuleInstancesDataSource{}
)

// NewSupplyChainGroupRuleInstancesDataSource registers data.prisma-airs_supply_chain_group_rule_instances.
func NewSupplyChainGroupRuleInstancesDataSource() datasource.DataSource {
	return &supplyChainGroupRuleInstancesDataSource{}
}

type supplyChainGroupRuleInstancesDataSource struct {
	client *modelsecurity.Client
}

type SupplyChainGroupRuleInstancesDataSourceModel struct {
	SupplyChainGroupUUID types.String                        `tfsdk:"supply_chain_group_uuid"`
	ArtifactType         types.String                        `tfsdk:"artifact_type"`
	SecurityRuleUUID     types.String                        `tfsdk:"security_rule_uuid"`
	State                types.String                        `tfsdk:"state"`
	IsCustom             types.Bool                          `tfsdk:"is_custom"`
	Items                []SupplyChainGroupRuleInstanceModel `tfsdk:"items"`
	TotalCount           types.Int64                         `tfsdk:"total_count"`
}

type SupplyChainGroupRuleInstanceModel struct {
	UUID              types.String `tfsdk:"uuid"`
	SecurityGroupUUID types.String `tfsdk:"security_group_uuid"`
	SecurityRuleUUID  types.String `tfsdk:"security_rule_uuid"`
	CustomRuleUUID    types.String `tfsdk:"custom_rule_uuid"`
	RuleName          types.String `tfsdk:"rule_name"`
	ArtifactType      types.String `tfsdk:"artifact_type"`
	State             types.String `tfsdk:"state"`
	FieldValues       types.Map    `tfsdk:"field_values"`
	TSGID             types.String `tfsdk:"tsg_id"`
	CreatedAt         types.String `tfsdk:"created_at"`
	UpdatedAt         types.String `tfsdk:"updated_at"`
}

func (d *supplyChainGroupRuleInstancesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_group_rule_instances"
}

func (d *supplyChainGroupRuleInstancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists rule instances attached to a unified Supply Chain Security Group (SCSG) so rule_instance_uuid values can be discovered in Terraform and managed with prisma-airs_supply_chain_group_rule.",
		Attributes: map[string]schema.Attribute{
			"supply_chain_group_uuid": schema.StringAttribute{
				Required:    true,
				Description: "UUID of the Supply Chain Security Group whose rule instances to list.",
				Validators:  uuidValidators(),
			},
			"artifact_type": schema.StringAttribute{
				Optional:    true,
				Description: "Optional artifact type filter (MODEL or SKILL).",
				Validators:  []validator.String{stringvalidator.OneOf(validArtifactTypes...)},
			},
			"security_rule_uuid": schema.StringAttribute{
				Optional:    true,
				Description: "Optional built-in catalog security rule UUID filter.",
				Validators:  uuidValidators(),
			},
			"state": schema.StringAttribute{
				Optional:    true,
				Description: "Optional rule enforcement state filter (DISABLED, ALLOWING, BLOCKING).",
				Validators:  []validator.String{stringvalidator.OneOf(validRuleStates...)},
			},
			"is_custom": schema.BoolAttribute{
				Optional:    true,
				Description: "Optional filter selecting custom rules (true) or built-in rules (false).",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of returned rule instances.",
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Rule instances attached to the Supply Chain Security Group.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uuid": schema.StringAttribute{
							Computed:    true,
							Description: "Rule instance UUID (pass as rule_instance_uuid to prisma-airs_supply_chain_group_rule).",
						},
						"security_group_uuid": schema.StringAttribute{
							Computed:    true,
							Description: "UUID of the child artifact security group owning this rule instance.",
						},
						"security_rule_uuid": schema.StringAttribute{
							Computed:    true,
							Description: "Catalog security rule UUID, when backed by a built-in rule.",
						},
						"custom_rule_uuid": schema.StringAttribute{
							Computed:    true,
							Description: "Custom rule UUID, when backed by a custom rule.",
						},
						"rule_name": schema.StringAttribute{
							Computed:    true,
							Description: "Display name of the underlying security rule, when reported.",
						},
						"artifact_type": schema.StringAttribute{
							Computed:    true,
							Description: "Artifact family governed by this rule instance (MODEL or SKILL).",
						},
						"state": schema.StringAttribute{
							Computed:    true,
							Description: "Current rule enforcement state (DISABLED, ALLOWING, BLOCKING).",
						},
						"field_values": schema.MapAttribute{
							Computed:    true,
							ElementType: types.ListType{ElemType: types.StringType},
							Description: "Current custom rule field values keyed by field attribute name.",
						},
						"tsg_id": schema.StringAttribute{
							Computed:    true,
							Description: "Tenant Service Group ID.",
						},
						"created_at": schema.StringAttribute{
							Computed:    true,
							Description: "Creation timestamp.",
						},
						"updated_at": schema.StringAttribute{
							Computed:    true,
							Description: "Last update timestamp.",
						},
					},
				},
			},
		},
	}
}

func (d *supplyChainGroupRuleInstancesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, diags := getModelSecClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	d.client = client
}

func (d *supplyChainGroupRuleInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state SupplyChainGroupRuleInstancesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := modelsecurity.SupplyChainRuleInstanceListOpts{
		ArtifactType:     state.ArtifactType.ValueString(),
		SecurityRuleUUID: state.SecurityRuleUUID.ValueString(),
		State:            state.State.ValueString(),
	}
	if !state.IsCustom.IsNull() && !state.IsCustom.IsUnknown() {
		v := state.IsCustom.ValueBool()
		opts.IsCustom = &v
	}

	rows, err := d.client.SupplyChainGroups.ListAllRuleInstances(ctx, state.SupplyChainGroupUUID.ValueString(), opts, aisec.CollectOptions{Limit: 100})
	if err != nil {
		resp.Diagnostics.AddError("Failed to list supply chain group rule instances", modelSecError(err))
		return
	}

	state.Items = make([]SupplyChainGroupRuleInstanceModel, 0, len(rows))
	for _, row := range rows {
		ruleName := types.StringNull()
		if embedded, ok := row.Rule.Get(); ok && embedded.Name != "" {
			ruleName = types.StringValue(embedded.Name)
		} else if custom, ok := row.CustomRule.Get(); ok && custom.Name != "" {
			ruleName = types.StringValue(custom.Name)
		}

		converted := map[string][]string{}
		if row.FieldValues != nil {
			for k, rawVal := range *row.FieldValues {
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
		fieldVals, diags := types.MapValueFrom(ctx, types.ListType{ElemType: types.StringType}, converted)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		state.Items = append(state.Items, SupplyChainGroupRuleInstanceModel{
			UUID:              types.StringValue(row.UUID),
			SecurityGroupUUID: types.StringValue(row.SecurityGroupUUID),
			SecurityRuleUUID:  optionalStringValue(row.SecurityRuleUUID),
			CustomRuleUUID:    optionalStringValue(row.CustomRuleUUID),
			RuleName:          ruleName,
			ArtifactType:      types.StringValue(string(row.ArtifactType)),
			State:             types.StringValue(string(row.State)),
			FieldValues:       fieldVals,
			TSGID:             types.StringValue(row.TSGID),
			CreatedAt:         types.StringValue(row.CreatedAt),
			UpdatedAt:         types.StringValue(row.UpdatedAt),
		})
	}
	state.TotalCount = types.Int64Value(int64(len(state.Items)))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
