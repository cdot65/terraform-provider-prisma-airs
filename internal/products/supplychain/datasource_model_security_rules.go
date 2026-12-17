package supplychain

import (
	"context"
	"strings"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &modelSecurityRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &modelSecurityRulesDataSource{}
)

func NewModelSecurityRulesDataSource() datasource.DataSource {
	return &modelSecurityRulesDataSource{}
}

type modelSecurityRulesDataSource struct {
	client *modelsecurity.Client
}

type ModelSecurityRulesDataSourceModel struct {
	ArtifactType types.String             `tfsdk:"artifact_type"`
	Generation   types.Int64              `tfsdk:"generation"`
	SourceType   types.String             `tfsdk:"source_type"`
	SearchQuery  types.String             `tfsdk:"search_query"`
	Rules        []ModelSecurityRuleModel `tfsdk:"rules"`
}

type ModelSecurityRuleModel struct {
	UUID         types.String `tfsdk:"uuid"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	SourceType   types.String `tfsdk:"source_type"`
	RuleType     types.String `tfsdk:"rule_type"`
	ArtifactType types.String `tfsdk:"artifact_type"`
	DefaultState types.String `tfsdk:"default_state"`
	CreatedAt    types.String `tfsdk:"created_at"`
}

func (d *modelSecurityRulesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_security_rules"
}

func (d *modelSecurityRulesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches the catalog of Supply Chain / Model Security rules, optionally filtered by artifact type, generation, source type, or search query.",
		Attributes: map[string]schema.Attribute{
			"artifact_type": schema.StringAttribute{
				Optional:    true,
				Description: "Optional artifact type filter (MODEL or SKILL).",
				Validators:  []validator.String{stringvalidator.OneOf(validArtifactTypes...)},
			},
			"generation": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional historical rule-catalog snapshot generation.",
				Validators:  []validator.Int64{int64validator.AtLeast(1)},
			},
			"source_type": schema.StringAttribute{
				Optional:    true,
				Description: "Optional compatible source type filter (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL).",
				Validators:  []validator.String{stringvalidator.OneOf(validModelSourceTypes...)},
			},
			"search_query": schema.StringAttribute{
				Optional:    true,
				Description: "Optional search query matching rule name or description.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"rules": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of security rules.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uuid": schema.StringAttribute{
							Computed:    true,
							Description: "Rule UUID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Rule name.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Rule description.",
						},
						"source_type": schema.StringAttribute{
							Computed:    true,
							Description: "Compatible source types (comma-separated).",
						},
						"rule_type": schema.StringAttribute{
							Computed:    true,
							Description: "Rule type (METADATA, ARTIFACT).",
						},
						"artifact_type": schema.StringAttribute{
							Computed:    true,
							Description: "Artifact family for this rule (MODEL or SKILL), when reported.",
						},
						"default_state": schema.StringAttribute{
							Computed:    true,
							Description: "Default rule state (DISABLED, ALLOWING, BLOCKING).",
						},
						"created_at": schema.StringAttribute{
							Computed:    true,
							Description: "Creation timestamp.",
						},
					},
				},
			},
		},
	}
}

func (d *modelSecurityRulesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *modelSecurityRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state ModelSecurityRulesDataSourceModel
	if req.Config.Raw.Type() != nil && !req.Config.Raw.IsNull() {
		resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	opts := modelsecurity.RuleListOpts{}
	if !state.ArtifactType.IsNull() && !state.ArtifactType.IsUnknown() {
		opts.ArtifactType = state.ArtifactType.ValueString()
	}
	if !state.Generation.IsNull() && !state.Generation.IsUnknown() {
		gen := state.Generation.ValueInt64()
		opts.Generation = &gen
	}
	if !state.SourceType.IsNull() && !state.SourceType.IsUnknown() {
		opts.SourceType = state.SourceType.ValueString()
	}
	if !state.SearchQuery.IsNull() && !state.SearchQuery.IsUnknown() {
		opts.SearchQuery = state.SearchQuery.ValueString()
	}

	items, err := d.client.SecurityRules.ListAll(ctx, opts, aisec.CollectOptions{Limit: 100})
	if err != nil {
		resp.Diagnostics.AddError("Failed to list model security rules", modelSecError(err))
		return
	}

	state.Rules = make([]ModelSecurityRuleModel, 0, len(items))
	for _, item := range items {
		sourceTypes := ""
		if len(item.CompatibleSources) > 0 {
			parts := make([]string, len(item.CompatibleSources))
			for j, s := range item.CompatibleSources {
				parts[j] = string(s)
			}
			sourceTypes = strings.Join(parts, ",")
		}
		artType := types.StringNull()
		if item.ArtifactType != nil && *item.ArtifactType != "" {
			artType = types.StringValue(string(*item.ArtifactType))
		}
		state.Rules = append(state.Rules, ModelSecurityRuleModel{
			UUID:         types.StringValue(item.UUID),
			Name:         types.StringValue(item.Name),
			Description:  types.StringValue(item.Description),
			SourceType:   types.StringValue(sourceTypes),
			RuleType:     types.StringValue(string(item.RuleType)),
			ArtifactType: artType,
			DefaultState: types.StringValue(string(item.DefaultState)),
			CreatedAt:    types.StringValue(""),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
