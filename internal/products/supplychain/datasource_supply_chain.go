package supplychain

import (
	"context"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	msschema "github.com/cdot65/prisma-airs-go/aisec/modelsecurity/schema"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &supplyChainGroupsDataSource{}
	_ datasource.DataSourceWithConfigure = &supplyChainGroupsDataSource{}
	_ datasource.DataSource              = &supplyChainArtifactOverridesDataSource{}
	_ datasource.DataSourceWithConfigure = &supplyChainArtifactOverridesDataSource{}
	_ datasource.DataSource              = &supplyChainArtifactsDataSource{}
	_ datasource.DataSourceWithConfigure = &supplyChainArtifactsDataSource{}
	_ datasource.DataSource              = &supplyChainArtifactScansDataSource{}
	_ datasource.DataSourceWithConfigure = &supplyChainArtifactScansDataSource{}
)

// --- data.prisma-airs_supply_chain_groups ---

func NewSupplyChainGroupsDataSource() datasource.DataSource {
	return &supplyChainGroupsDataSource{}
}

type supplyChainGroupsDataSource struct {
	client *modelsecurity.Client
}

type SupplyChainGroupsDataSourceModel struct {
	SearchQuery types.String                   `tfsdk:"search_query"`
	SourceTypes types.List                     `tfsdk:"source_types"`
	SortField   types.String                   `tfsdk:"sort_field"`
	SortDir     types.String                   `tfsdk:"sort_dir"`
	Items       []SupplyChainGroupSummaryModel `tfsdk:"items"`
	TotalCount  types.Int64                    `tfsdk:"total_count"`
}

type SupplyChainGroupSummaryModel struct {
	UUID                  types.String `tfsdk:"uuid"`
	TSGID                 types.String `tfsdk:"tsg_id"`
	Name                  types.String `tfsdk:"name"`
	Description           types.String `tfsdk:"description"`
	State                 types.String `tfsdk:"state"`
	IsTombstone           types.Bool   `tfsdk:"is_tombstone"`
	Version               types.Int64  `tfsdk:"version"`
	ArtifactSgCount       types.Int64  `tfsdk:"artifact_sg_count"`
	EnabledModelRuleCount types.Int64  `tfsdk:"enabled_model_rule_count"`
	TotalModelRuleCount   types.Int64  `tfsdk:"total_model_rule_count"`
	EnabledSkillRuleCount types.Int64  `tfsdk:"enabled_skill_rule_count"`
	TotalSkillRuleCount   types.Int64  `tfsdk:"total_skill_rule_count"`
	ModelSourceTypes      types.List   `tfsdk:"model_source_types"`
	CreatedAt             types.String `tfsdk:"created_at"`
	UpdatedAt             types.String `tfsdk:"updated_at"`
}

func (d *supplyChainGroupsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_groups"
}

func (d *supplyChainGroupsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists unified Supply Chain Security Groups (SCSGs) and their rule/source rollup counts.",
		Attributes: map[string]schema.Attribute{
			"search_query": schema.StringAttribute{
				Optional:    true,
				Description: "Optional search query matching group name or description.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"source_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Optional MODEL source-type filters.",
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf(validModelSourceTypes...))},
			},
			"sort_field": schema.StringAttribute{
				Optional:    true,
				Description: "Sort field (created_at, updated_at, name).",
				Validators:  []validator.String{stringvalidator.OneOf("created_at", "updated_at", "name")},
			},
			"sort_dir": schema.StringAttribute{
				Optional:    true,
				Description: "Sort direction (asc or desc).",
				Validators:  []validator.String{stringvalidator.OneOf("asc", "desc")},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of returned supply chain security groups.",
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Supply chain security groups matching the filter.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uuid":                     schema.StringAttribute{Computed: true, Description: "Supply chain security group UUID."},
						"tsg_id":                   schema.StringAttribute{Computed: true, Description: "Tenant Service Group ID."},
						"name":                     schema.StringAttribute{Computed: true, Description: "Group name."},
						"description":              schema.StringAttribute{Computed: true, Description: "Group description."},
						"state":                    schema.StringAttribute{Computed: true, Description: "Lifecycle state."},
						"is_tombstone":             schema.BoolAttribute{Computed: true, Description: "Whether the group is tombstoned."},
						"version":                  schema.Int64Attribute{Computed: true, Description: "Group version."},
						"artifact_sg_count":        schema.Int64Attribute{Computed: true, Description: "Number of child artifact security groups."},
						"enabled_model_rule_count": schema.Int64Attribute{Computed: true, Description: "Count of enabled MODEL rules."},
						"total_model_rule_count":   schema.Int64Attribute{Computed: true, Description: "Total MODEL rules."},
						"enabled_skill_rule_count": schema.Int64Attribute{Computed: true, Description: "Count of enabled SKILL rules."},
						"total_skill_rule_count":   schema.Int64Attribute{Computed: true, Description: "Total SKILL rules."},
						"model_source_types":       schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Attached MODEL source types."},
						"created_at":               schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
						"updated_at":               schema.StringAttribute{Computed: true, Description: "Last update timestamp."},
					},
				},
			},
		},
	}
}

func (d *supplyChainGroupsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *supplyChainGroupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state SupplyChainGroupsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := modelsecurity.SupplyChainGroupListOpts{
		SearchQuery: state.SearchQuery.ValueString(),
		SortField:   state.SortField.ValueString(),
		SortDir:     state.SortDir.ValueString(),
	}
	if !state.SourceTypes.IsNull() && !state.SourceTypes.IsUnknown() {
		resp.Diagnostics.Append(state.SourceTypes.ElementsAs(ctx, &opts.SourceTypes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	rows, err := d.client.SupplyChainGroups.ListAll(ctx, opts, aisec.CollectOptions{Limit: 100})
	if err != nil {
		resp.Diagnostics.AddError("Failed to list supply chain security groups", modelSecError(err))
		return
	}

	state.Items = make([]SupplyChainGroupSummaryModel, 0, len(rows))
	for _, row := range rows {
		sources := types.ListNull(types.StringType)
		if row.ModelSourceTypes != nil {
			vals := make([]string, 0, len(*row.ModelSourceTypes))
			for _, st := range *row.ModelSourceTypes {
				vals = append(vals, string(st))
			}
			var diags diag.Diagnostics
			sources, diags = types.ListValueFrom(ctx, types.StringType, vals)
			resp.Diagnostics.Append(diags...)
		}
		state.Items = append(state.Items, SupplyChainGroupSummaryModel{
			UUID:                  types.StringValue(row.UUID),
			TSGID:                 types.StringValue(row.TSGID),
			Name:                  types.StringValue(row.Name),
			Description:           types.StringValue(row.Description),
			State:                 types.StringValue(string(row.State)),
			IsTombstone:           types.BoolValue(row.IsTombstone),
			Version:               types.Int64Value(row.Version),
			ArtifactSgCount:       int64Pointer(row.ArtifactSgCount),
			EnabledModelRuleCount: int64Pointer(row.EnabledModelRuleCount),
			TotalModelRuleCount:   int64Pointer(row.TotalModelRuleCount),
			EnabledSkillRuleCount: int64Pointer(row.EnabledSkillRuleCount),
			TotalSkillRuleCount:   int64Pointer(row.TotalSkillRuleCount),
			ModelSourceTypes:      sources,
			CreatedAt:             types.StringValue(row.CreatedAt),
			UpdatedAt:             types.StringValue(row.UpdatedAt),
		})
	}
	state.TotalCount = types.Int64Value(int64(len(state.Items)))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// --- data.prisma-airs_supply_chain_artifact_overrides ---

func NewSupplyChainArtifactOverridesDataSource() datasource.DataSource {
	return &supplyChainArtifactOverridesDataSource{}
}

type supplyChainArtifactOverridesDataSource struct {
	client *modelsecurity.Client
}

type SupplyChainArtifactOverridesDataSourceModel struct {
	ArtifactType types.String                              `tfsdk:"artifact_type"`
	ArtifactName types.String                              `tfsdk:"artifact_name"`
	Fingerprint  types.String                              `tfsdk:"fingerprint"`
	TrustedBy    types.String                              `tfsdk:"trusted_by"`
	Q            types.String                              `tfsdk:"q"`
	SortField    types.String                              `tfsdk:"sort_field"`
	SortDir      types.String                              `tfsdk:"sort_dir"`
	Items        []SupplyChainArtifactOverrideSummaryModel `tfsdk:"items"`
	TotalCount   types.Int64                               `tfsdk:"total_count"`
}

type SupplyChainArtifactOverrideSummaryModel struct {
	UUID             types.String `tfsdk:"uuid"`
	TSGID            types.String `tfsdk:"tsg_id"`
	ArtifactName     types.String `tfsdk:"artifact_name"`
	ArtifactType     types.String `tfsdk:"artifact_type"`
	Fingerprint      types.String `tfsdk:"fingerprint"`
	Decision         types.String `tfsdk:"decision"`
	TrustedBy        types.String `tfsdk:"trusted_by"`
	Reason           types.String `tfsdk:"reason"`
	OriginalScanUUID types.String `tfsdk:"original_scan_uuid"`
	CreatedBy        types.String `tfsdk:"created_by"`
	Version          types.Int64  `tfsdk:"version"`
	CreatedAt        types.String `tfsdk:"created_at"`
	UpdatedAt        types.String `tfsdk:"updated_at"`
}

func (d *supplyChainArtifactOverridesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_artifact_overrides"
}

func (d *supplyChainArtifactOverridesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists GA Supply Chain artifact trust overrides.",
		Attributes: map[string]schema.Attribute{
			"artifact_type": schema.StringAttribute{
				Optional:    true,
				Description: "Optional artifact type filter (SKILL).",
				Validators:  []validator.String{stringvalidator.OneOf("SKILL")},
			},
			"artifact_name": schema.StringAttribute{
				Optional:    true,
				Description: "Optional exact or substring artifact name filter.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"fingerprint": schema.StringAttribute{
				Optional:    true,
				Description: "Optional 64-character lowercase SHA-256 fingerprint filter.",
				Validators:  []validator.String{stringvalidator.RegexMatches(fingerprintRegex, "Must be 64 lowercase hexadecimal characters.")},
			},
			"trusted_by": schema.StringAttribute{
				Optional:    true,
				Description: "Optional trusting-identity filter.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"q": schema.StringAttribute{
				Optional:    true,
				Description: "Optional free-text search query across artifact name and trusted_by.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"sort_field": schema.StringAttribute{
				Optional:    true,
				Description: "Sort field (artifact_name, trusted_by, created_at).",
				Validators:  []validator.String{stringvalidator.OneOf("artifact_name", "trusted_by", "created_at")},
			},
			"sort_dir": schema.StringAttribute{
				Optional:    true,
				Description: "Sort direction (asc or desc).",
				Validators:  []validator.String{stringvalidator.OneOf("asc", "desc")},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of returned artifact overrides.",
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Artifact trust overrides matching the filter.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uuid":               schema.StringAttribute{Computed: true, Description: "Artifact override UUID."},
						"tsg_id":             schema.StringAttribute{Computed: true, Description: "Tenant Service Group ID."},
						"artifact_name":      schema.StringAttribute{Computed: true, Description: "Trusted artifact name."},
						"artifact_type":      schema.StringAttribute{Computed: true, Description: "Artifact type."},
						"fingerprint":        schema.StringAttribute{Computed: true, Description: "Artifact SHA-256 fingerprint."},
						"decision":           schema.StringAttribute{Computed: true, Description: "Override decision."},
						"trusted_by":         schema.StringAttribute{Computed: true, Description: "Trusting identity."},
						"reason":             schema.StringAttribute{Computed: true, Description: "Optional justification."},
						"original_scan_uuid": schema.StringAttribute{Computed: true, Description: "Optional originating scan UUID."},
						"created_by":         schema.StringAttribute{Computed: true, Description: "Creator identity."},
						"version":            schema.Int64Attribute{Computed: true, Description: "Override version."},
						"created_at":         schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
						"updated_at":         schema.StringAttribute{Computed: true, Description: "Last update timestamp."},
					},
				},
			},
		},
	}
}

func (d *supplyChainArtifactOverridesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *supplyChainArtifactOverridesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state SupplyChainArtifactOverridesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := modelsecurity.ArtifactOverrideListOpts{
		ArtifactType: state.ArtifactType.ValueString(),
		ArtifactName: state.ArtifactName.ValueString(),
		Fingerprint:  state.Fingerprint.ValueString(),
		TrustedBy:    state.TrustedBy.ValueString(),
		Q:            state.Q.ValueString(),
		SortField:    state.SortField.ValueString(),
		SortDir:      state.SortDir.ValueString(),
	}

	rows, err := d.client.ArtifactOverrides.ListAll(ctx, opts, aisec.CollectOptions{Limit: 100})
	if err != nil {
		resp.Diagnostics.AddError("Failed to list supply chain artifact overrides", modelSecError(err))
		return
	}

	state.Items = make([]SupplyChainArtifactOverrideSummaryModel, 0, len(rows))
	for _, row := range rows {
		state.Items = append(state.Items, SupplyChainArtifactOverrideSummaryModel{
			UUID:             types.StringValue(row.UUID),
			TSGID:            types.StringValue(row.TSGID),
			ArtifactName:     types.StringValue(row.ArtifactName),
			ArtifactType:     types.StringValue(row.ArtifactType),
			Fingerprint:      types.StringValue(row.Fingerprint),
			Decision:         types.StringValue(string(row.Decision)),
			TrustedBy:        types.StringValue(row.TrustedBy),
			Reason:           stringPointer(row.Reason),
			OriginalScanUUID: stringPointer(row.OriginalScanUUID),
			CreatedBy:        types.StringValue(row.CreatedBy),
			Version:          types.Int64Value(row.Version),
			CreatedAt:        types.StringValue(row.CreatedAt),
			UpdatedAt:        types.StringValue(row.UpdatedAt),
		})
	}
	state.TotalCount = types.Int64Value(int64(len(state.Items)))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// --- data.prisma-airs_supply_chain_artifacts ---

func NewSupplyChainArtifactsDataSource() datasource.DataSource {
	return &supplyChainArtifactsDataSource{}
}

type supplyChainArtifactsDataSource struct {
	client *modelsecurity.Client
}

type SupplyChainArtifactsDataSourceModel struct {
	ArtifactType             types.String                      `tfsdk:"artifact_type"`
	SearchQuery              types.String                      `tfsdk:"search_query"`
	Fingerprint              types.String                      `tfsdk:"fingerprint"`
	LatestVersionOutcomes    types.List                        `tfsdk:"latest_version_outcomes"`
	LatestVersionSourceTypes types.List                        `tfsdk:"latest_version_source_types"`
	LatestVersionChannels    types.List                        `tfsdk:"latest_version_channels"`
	SortField                types.String                      `tfsdk:"sort_field"`
	SortOrder                types.String                      `tfsdk:"sort_order"`
	StartTime                types.String                      `tfsdk:"start_time"`
	EndTime                  types.String                      `tfsdk:"end_time"`
	Limit                    types.Int64                       `tfsdk:"limit"`
	Skip                     types.Int64                       `tfsdk:"skip"`
	Items                    []SupplyChainArtifactSummaryModel `tfsdk:"items"`
	TotalCount               types.Int64                       `tfsdk:"total_count"`
	CountCapped              types.Bool                        `tfsdk:"count_capped"`
}

type SupplyChainArtifactSummaryModel struct {
	UUID                     types.String `tfsdk:"uuid"`
	TSGID                    types.String `tfsdk:"tsg_id"`
	Name                     types.String `tfsdk:"name"`
	CreatedAt                types.String `tfsdk:"created_at"`
	UpdatedAt                types.String `tfsdk:"updated_at"`
	LatestVersionUUID        types.String `tfsdk:"latest_version_uuid"`
	LatestVersionRevision    types.String `tfsdk:"latest_version_revision"`
	LatestVersionFingerprint types.String `tfsdk:"latest_version_fingerprint"`
	LatestVersionOutcome     types.String `tfsdk:"latest_version_outcome"`
	LatestVersionScanTime    types.String `tfsdk:"latest_version_scan_time"`
	LatestVersionChannels    types.List   `tfsdk:"latest_version_channels"`
	LatestVersionSourceTypes types.List   `tfsdk:"latest_version_source_types"`
}

func (d *supplyChainArtifactsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_artifacts"
}

func (d *supplyChainArtifactsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads scanned Supply Chain artifacts from the Model Security data plane.",
		Attributes: map[string]schema.Attribute{
			"artifact_type": schema.StringAttribute{
				Required:    true,
				Description: "Required artifact type to list (MODEL or SKILL).",
				Validators:  []validator.String{stringvalidator.OneOf(validArtifactTypes...)},
			},
			"search_query": schema.StringAttribute{
				Optional:    true,
				Description: "Optional search query matching artifact name.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"fingerprint": schema.StringAttribute{
				Optional:    true,
				Description: "Optional exact 64-character lowercase SHA-256 fingerprint filter.",
				Validators:  []validator.String{stringvalidator.RegexMatches(fingerprintRegex, "Must be 64 lowercase hexadecimal characters.")},
			},
			"latest_version_outcomes": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Optional verdict filters (PENDING, ALLOWED, BLOCKED, ERROR).",
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("PENDING", "ALLOWED", "BLOCKED", "ERROR"))},
			},
			"latest_version_source_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Optional source-type filters.",
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf(validModelSourceTypes...))},
			},
			"latest_version_channels": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Optional scan-channel filters (UI, SDK, CI_CD, API).",
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("UI", "SDK", "CI_CD", "API"))},
			},
			"sort_field": schema.StringAttribute{
				Optional:    true,
				Description: "Optional sort field.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(64)},
			},
			"sort_order": schema.StringAttribute{
				Optional:    true,
				Description: "Optional sort direction (asc or desc).",
				Validators:  []validator.String{stringvalidator.OneOf("asc", "desc")},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Optional RFC3339 lower bound timestamp.",
				Validators:  []validator.String{stringvalidator.RegexMatches(timeRegex, "Use an RFC3339 timestamp.")},
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Optional RFC3339 upper bound timestamp.",
				Validators:  []validator.String{stringvalidator.RegexMatches(timeRegex, "Use an RFC3339 timestamp.")},
			},
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional single-page size (1 to 100). When omitted along with skip, all pages are collected.",
				Validators:  []validator.Int64{int64validator.Between(1, 100)},
			},
			"skip": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional nonnegative page offset.",
				Validators:  []validator.Int64{int64validator.AtLeast(0)},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Total items reported by the server, or count of returned items.",
			},
			"count_capped": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether total_count was capped by the service (when reported).",
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Scanned artifacts matching the filter.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uuid":                        schema.StringAttribute{Computed: true, Description: "Artifact UUID."},
						"tsg_id":                      schema.StringAttribute{Computed: true, Description: "Tenant Service Group ID."},
						"name":                        schema.StringAttribute{Computed: true, Description: "Artifact name."},
						"created_at":                  schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
						"updated_at":                  schema.StringAttribute{Computed: true, Description: "Last update timestamp."},
						"latest_version_uuid":         schema.StringAttribute{Computed: true, Description: "Latest scanned version UUID."},
						"latest_version_revision":     schema.StringAttribute{Computed: true, Description: "Latest version revision."},
						"latest_version_fingerprint":  schema.StringAttribute{Computed: true, Description: "Latest version content fingerprint."},
						"latest_version_outcome":      schema.StringAttribute{Computed: true, Description: "Latest version evaluation verdict."},
						"latest_version_scan_time":    schema.StringAttribute{Computed: true, Description: "Latest version scan timestamp."},
						"latest_version_channels":     schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Channels through which the latest version was scanned."},
						"latest_version_source_types": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Source types for the latest version."},
					},
				},
			},
		},
	}
}

func (d *supplyChainArtifactsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *supplyChainArtifactsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state SupplyChainArtifactsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := validateTimeRange(state.StartTime.ValueString(), state.EndTime.ValueString()); err != nil {
		resp.Diagnostics.AddError("Invalid time range", err.Error())
		return
	}

	opts := modelsecurity.ArtifactListOpts{
		ArtifactType: state.ArtifactType.ValueString(),
		SearchQuery:  state.SearchQuery.ValueString(),
		Fingerprint:  state.Fingerprint.ValueString(),
		SortField:    state.SortField.ValueString(),
		SortOrder:    state.SortOrder.ValueString(),
		StartTime:    state.StartTime.ValueString(),
		EndTime:      state.EndTime.ValueString(),
	}
	if !state.LatestVersionOutcomes.IsNull() && !state.LatestVersionOutcomes.IsUnknown() {
		resp.Diagnostics.Append(state.LatestVersionOutcomes.ElementsAs(ctx, &opts.LatestVersionOutcomes, false)...)
	}
	if !state.LatestVersionSourceTypes.IsNull() && !state.LatestVersionSourceTypes.IsUnknown() {
		resp.Diagnostics.Append(state.LatestVersionSourceTypes.ElementsAs(ctx, &opts.LatestVersionSourceTypes, false)...)
	}
	if !state.LatestVersionChannels.IsNull() && !state.LatestVersionChannels.IsUnknown() {
		resp.Diagnostics.Append(state.LatestVersionChannels.ElementsAs(ctx, &opts.LatestVersionChannels, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	var rows []msschema.ArtifactResponse
	var total int64
	capped := types.BoolNull()

	if !state.Limit.IsNull() || !state.Skip.IsNull() {
		if !state.Limit.IsNull() {
			opts.Limit = int(state.Limit.ValueInt64())
		}
		if !state.Skip.IsNull() {
			opts.Skip = int(state.Skip.ValueInt64())
		}
		page, err := d.client.Artifacts.List(ctx, opts)
		if err != nil {
			resp.Diagnostics.AddError("Failed to list supply chain artifacts", modelSecError(err))
			return
		}
		rows = page.Artifacts
		if t, ok := page.Pagination.TotalItems.Get(); ok {
			total = t
		} else {
			total = int64(len(rows))
		}
		capped = boolPointer(page.CountCapped)
	} else {
		var err error
		rows, err = d.client.Artifacts.ListAll(ctx, opts, aisec.CollectOptions{Limit: 100})
		if err != nil {
			resp.Diagnostics.AddError("Failed to list supply chain artifacts", modelSecError(err))
			return
		}
		total = int64(len(rows))
	}

	state.Items = make([]SupplyChainArtifactSummaryModel, 0, len(rows))
	for _, row := range rows {
		channels := types.ListNull(types.StringType)
		if raw, ok := row.LatestVersionChannels.Get(); ok {
			vals := make([]string, 0, len(raw))
			for _, c := range raw {
				vals = append(vals, string(c))
			}
			var diags diag.Diagnostics
			channels, diags = types.ListValueFrom(ctx, types.StringType, vals)
			resp.Diagnostics.Append(diags...)
		}
		sources := types.ListNull(types.StringType)
		if raw, ok := row.LatestVersionSourceTypes.Get(); ok {
			vals := make([]string, 0, len(raw))
			for _, st := range raw {
				vals = append(vals, string(st))
			}
			var diags diag.Diagnostics
			sources, diags = types.ListValueFrom(ctx, types.StringType, vals)
			resp.Diagnostics.Append(diags...)
		}
		outcome := types.StringNull()
		if v, ok := row.LatestVersionOutcome.Get(); ok && v != "" {
			outcome = types.StringValue(string(v))
		}
		state.Items = append(state.Items, SupplyChainArtifactSummaryModel{
			UUID:                     types.StringValue(row.UUID),
			TSGID:                    types.StringValue(row.TSGID),
			Name:                     types.StringValue(row.Name),
			CreatedAt:                types.StringValue(row.CreatedAt),
			UpdatedAt:                types.StringValue(row.UpdatedAt),
			LatestVersionUUID:        optionalStringValue(row.LatestVersionUUID),
			LatestVersionRevision:    optionalStringValue(row.LatestVersionRevision),
			LatestVersionFingerprint: optionalStringValue(row.LatestVersionFingerprint),
			LatestVersionOutcome:     outcome,
			LatestVersionScanTime:    optionalStringValue(row.LatestVersionScanTime),
			LatestVersionChannels:    channels,
			LatestVersionSourceTypes: sources,
		})
	}
	state.TotalCount = types.Int64Value(total)
	state.CountCapped = capped
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// --- data.prisma-airs_supply_chain_artifact_scans ---

func NewSupplyChainArtifactScansDataSource() datasource.DataSource {
	return &supplyChainArtifactScansDataSource{}
}

type supplyChainArtifactScansDataSource struct {
	client *modelsecurity.Client
}

type SupplyChainArtifactScansDataSourceModel struct {
	ParentUUID    types.String                          `tfsdk:"parent_uuid"`
	Statuses      types.List                            `tfsdk:"statuses"`
	ArtifactTypes types.List                            `tfsdk:"artifact_types"`
	Fingerprint   types.String                          `tfsdk:"fingerprint"`
	SearchQuery   types.String                          `tfsdk:"search_query"`
	SortField     types.String                          `tfsdk:"sort_field"`
	SortOrder     types.String                          `tfsdk:"sort_order"`
	StartTime     types.String                          `tfsdk:"start_time"`
	EndTime       types.String                          `tfsdk:"end_time"`
	Limit         types.Int64                           `tfsdk:"limit"`
	Skip          types.Int64                           `tfsdk:"skip"`
	Items         []SupplyChainArtifactScanSummaryModel `tfsdk:"items"`
	TotalCount    types.Int64                           `tfsdk:"total_count"`
	CountCapped   types.Bool                            `tfsdk:"count_capped"`
}

type SupplyChainArtifactScanEvalSummaryModel struct {
	OverrideApplied types.Bool  `tfsdk:"override_applied"`
	RulesPassed     types.Int64 `tfsdk:"rules_passed"`
	RulesFailed     types.Int64 `tfsdk:"rules_failed"`
	TotalRules      types.Int64 `tfsdk:"total_rules"`
}

type SupplyChainArtifactScanBatchSummaryModel struct {
	Total     types.Int64 `tfsdk:"total"`
	Completed types.Int64 `tfsdk:"completed"`
	Allowed   types.Int64 `tfsdk:"allowed"`
	Blocked   types.Int64 `tfsdk:"blocked"`
	Failed    types.Int64 `tfsdk:"failed"`
}

type SupplyChainArtifactScanSummaryModel struct {
	UUID                types.String                              `tfsdk:"uuid"`
	TSGID               types.String                              `tfsdk:"tsg_id"`
	Name                types.String                              `tfsdk:"name"`
	Status              types.String                              `tfsdk:"status"`
	SourceType          types.String                              `tfsdk:"source_type"`
	Channel             types.String                              `tfsdk:"channel"`
	ArtifactType        types.String                              `tfsdk:"artifact_type"`
	ArtifactUUID        types.String                              `tfsdk:"artifact_uuid"`
	ArtifactVersionUUID types.String                              `tfsdk:"artifact_version_uuid"`
	ParentUUID          types.String                              `tfsdk:"parent_uuid"`
	ScsgUUID            types.String                              `tfsdk:"scsg_uuid"`
	ScsgName            types.String                              `tfsdk:"scsg_name"`
	Fingerprint         types.String                              `tfsdk:"fingerprint"`
	URI                 types.String                              `tfsdk:"uri"`
	EvalOutcome         types.String                              `tfsdk:"eval_outcome"`
	DurationSeconds     types.Int64                               `tfsdk:"duration_seconds"`
	ErrorMessage        types.String                              `tfsdk:"error_message"`
	CreatedAt           types.String                              `tfsdk:"created_at"`
	UpdatedAt           types.String                              `tfsdk:"updated_at"`
	EvalSummary         *SupplyChainArtifactScanEvalSummaryModel  `tfsdk:"eval_summary"`
	BatchSummary        *SupplyChainArtifactScanBatchSummaryModel `tfsdk:"batch_summary"`
}

func (d *supplyChainArtifactScansDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_artifact_scans"
}

func (d *supplyChainArtifactScansDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads Supply Chain artifact scans from the Model Security data plane without starting a scan or modifying state.",
		Attributes: map[string]schema.Attribute{
			"parent_uuid": schema.StringAttribute{
				Optional:    true,
				Description: "Optional batch parent scan UUID to list child scans.",
				Validators:  uuidValidators(),
			},
			"statuses": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Optional scan lifecycle status filters (CLASSIFYING, ANALYZING, PARTIALLY_COMPLETED, COMPLETED, FAILED).",
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf(validArtifactScanStatuses...))},
			},
			"artifact_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Optional artifact type filters (MODEL, SKILL).",
				Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf(validArtifactTypes...))},
			},
			"fingerprint": schema.StringAttribute{
				Optional:    true,
				Description: "Optional exact 64-character lowercase SHA-256 fingerprint filter.",
				Validators:  []validator.String{stringvalidator.RegexMatches(fingerprintRegex, "Must be 64 lowercase hexadecimal characters.")},
			},
			"search_query": schema.StringAttribute{
				Optional:    true,
				Description: "Optional search query matching scan name or UUID.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(256)},
			},
			"sort_field": schema.StringAttribute{
				Optional:    true,
				Description: "Optional sort field.",
				Validators:  []validator.String{stringvalidator.LengthAtMost(64)},
			},
			"sort_order": schema.StringAttribute{
				Optional:    true,
				Description: "Optional sort direction (asc or desc).",
				Validators:  []validator.String{stringvalidator.OneOf("asc", "desc")},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "Optional RFC3339 lower bound timestamp.",
				Validators:  []validator.String{stringvalidator.RegexMatches(timeRegex, "Use an RFC3339 timestamp.")},
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "Optional RFC3339 upper bound timestamp.",
				Validators:  []validator.String{stringvalidator.RegexMatches(timeRegex, "Use an RFC3339 timestamp.")},
			},
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional single-page size (1 to 100). When omitted along with skip, all pages are collected.",
				Validators:  []validator.Int64{int64validator.Between(1, 100)},
			},
			"skip": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional nonnegative page offset.",
				Validators:  []validator.Int64{int64validator.AtLeast(0)},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Total items reported by the server, or count of returned scans.",
			},
			"count_capped": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether total_count was capped by the service (when reported).",
			},
			"items": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Artifact scans matching the filter.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"uuid":                  schema.StringAttribute{Computed: true, Description: "Scan UUID."},
						"tsg_id":                schema.StringAttribute{Computed: true, Description: "Tenant Service Group ID."},
						"name":                  schema.StringAttribute{Computed: true, Description: "Scan display name."},
						"status":                schema.StringAttribute{Computed: true, Description: "Scan lifecycle status."},
						"source_type":           schema.StringAttribute{Computed: true, Description: "Artifact source type."},
						"channel":               schema.StringAttribute{Computed: true, Description: "Channel that initiated the scan."},
						"artifact_type":         schema.StringAttribute{Computed: true, Description: "Classified artifact type (MODEL or SKILL)."},
						"artifact_uuid":         schema.StringAttribute{Computed: true, Description: "Identified artifact UUID."},
						"artifact_version_uuid": schema.StringAttribute{Computed: true, Description: "Identified artifact version UUID."},
						"parent_uuid":           schema.StringAttribute{Computed: true, Description: "Parent batch scan UUID, if part of a batch."},
						"scsg_uuid":             schema.StringAttribute{Computed: true, Description: "Evaluating supply chain security group UUID."},
						"scsg_name":             schema.StringAttribute{Computed: true, Description: "Evaluating supply chain security group name."},
						"fingerprint":           schema.StringAttribute{Computed: true, Description: "Artifact content fingerprint."},
						"uri":                   schema.StringAttribute{Computed: true, Description: "Artifact origin URI."},
						"eval_outcome":          schema.StringAttribute{Computed: true, Description: "Evaluation verdict (PENDING, ALLOWED, BLOCKED, ERROR)."},
						"duration_seconds":      schema.Int64Attribute{Computed: true, Description: "Scan duration in seconds."},
						"error_message":         schema.StringAttribute{Computed: true, Description: "Failure message, when the scan failed."},
						"created_at":            schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
						"updated_at":            schema.StringAttribute{Computed: true, Description: "Last update timestamp."},
						"eval_summary": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Summary of rule evaluation counts, when the scan completed.",
							Attributes: map[string]schema.Attribute{
								"override_applied": schema.BoolAttribute{Computed: true, Description: "Whether an artifact trust override decided the verdict."},
								"rules_passed":     schema.Int64Attribute{Computed: true, Description: "Number of passing rules."},
								"rules_failed":     schema.Int64Attribute{Computed: true, Description: "Number of failing rules."},
								"total_rules":      schema.Int64Attribute{Computed: true, Description: "Total evaluated rules."},
							},
						},
						"batch_summary": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Progress summary across child scans for batch parent scans.",
							Attributes: map[string]schema.Attribute{
								"total":     schema.Int64Attribute{Computed: true, Description: "Total child scans."},
								"completed": schema.Int64Attribute{Computed: true, Description: "Completed child scans."},
								"allowed":   schema.Int64Attribute{Computed: true, Description: "Allowed child scans."},
								"blocked":   schema.Int64Attribute{Computed: true, Description: "Blocked child scans."},
								"failed":    schema.Int64Attribute{Computed: true, Description: "Failed child scans."},
							},
						},
					},
				},
			},
		},
	}
}

func (d *supplyChainArtifactScansDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *supplyChainArtifactScansDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state SupplyChainArtifactScansDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := validateTimeRange(state.StartTime.ValueString(), state.EndTime.ValueString()); err != nil {
		resp.Diagnostics.AddError("Invalid time range", err.Error())
		return
	}

	opts := modelsecurity.ArtifactScanListOpts{
		ParentUUID:  state.ParentUUID.ValueString(),
		Fingerprint: state.Fingerprint.ValueString(),
		SearchQuery: state.SearchQuery.ValueString(),
		SortField:   state.SortField.ValueString(),
		SortOrder:   state.SortOrder.ValueString(),
		StartTime:   state.StartTime.ValueString(),
		EndTime:     state.EndTime.ValueString(),
	}
	if !state.Statuses.IsNull() && !state.Statuses.IsUnknown() {
		resp.Diagnostics.Append(state.Statuses.ElementsAs(ctx, &opts.Statuses, false)...)
	}
	if !state.ArtifactTypes.IsNull() && !state.ArtifactTypes.IsUnknown() {
		resp.Diagnostics.Append(state.ArtifactTypes.ElementsAs(ctx, &opts.ArtifactTypes, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	var rows []msschema.ArtifactScanDetailResponse
	var total int64
	capped := types.BoolNull()

	if !state.Limit.IsNull() || !state.Skip.IsNull() {
		if !state.Limit.IsNull() {
			opts.Limit = int(state.Limit.ValueInt64())
		}
		if !state.Skip.IsNull() {
			opts.Skip = int(state.Skip.ValueInt64())
		}
		page, err := d.client.ArtifactScans.List(ctx, opts)
		if err != nil {
			resp.Diagnostics.AddError("Failed to list supply chain artifact scans", modelSecError(err))
			return
		}
		rows = page.Scans
		if t, ok := page.Pagination.TotalItems.Get(); ok {
			total = t
		} else {
			total = int64(len(rows))
		}
		capped = boolPointer(page.CountCapped)
	} else {
		var err error
		rows, err = d.client.ArtifactScans.ListAll(ctx, opts, aisec.CollectOptions{Limit: 100})
		if err != nil {
			resp.Diagnostics.AddError("Failed to list supply chain artifact scans", modelSecError(err))
			return
		}
		total = int64(len(rows))
	}

	state.Items = make([]SupplyChainArtifactScanSummaryModel, 0, len(rows))
	for _, row := range rows {
		artType := types.StringNull()
		if v, ok := row.ArtifactType.Get(); ok && v != "" {
			artType = types.StringValue(string(v))
		}
		outcome := types.StringNull()
		if v, ok := row.EvalOutcome.Get(); ok && v != "" {
			outcome = types.StringValue(string(v))
		}
		duration := types.Int64Null()
		if v, ok := row.DurationSeconds.Get(); ok {
			duration = types.Int64Value(v)
		}
		var evalSummary *SupplyChainArtifactScanEvalSummaryModel
		if v, ok := row.EvalSummary.Get(); ok {
			evalSummary = &SupplyChainArtifactScanEvalSummaryModel{
				OverrideApplied: boolPointer(v.OverrideApplied),
				RulesPassed:     int64Pointer(v.RulesPassed),
				RulesFailed:     int64Pointer(v.RulesFailed),
				TotalRules:      int64Pointer(v.TotalRules),
			}
		}
		var batchSummary *SupplyChainArtifactScanBatchSummaryModel
		if v, ok := row.BatchSummary.Get(); ok {
			batchSummary = &SupplyChainArtifactScanBatchSummaryModel{
				Total:     types.Int64Value(v.Total),
				Completed: types.Int64Value(v.Completed),
				Allowed:   types.Int64Value(v.Allowed),
				Blocked:   types.Int64Value(v.Blocked),
				Failed:    types.Int64Value(v.Failed),
			}
		}
		state.Items = append(state.Items, SupplyChainArtifactScanSummaryModel{
			UUID:                types.StringValue(row.UUID),
			TSGID:               types.StringValue(row.TSGID),
			Name:                types.StringValue(row.Name),
			Status:              types.StringValue(string(row.Status)),
			SourceType:          types.StringValue(string(row.SourceType)),
			Channel:             types.StringValue(string(row.Channel)),
			ArtifactType:        artType,
			ArtifactUUID:        optionalStringValue(row.ArtifactUUID),
			ArtifactVersionUUID: optionalStringValue(row.ArtifactVersionUUID),
			ParentUUID:          optionalStringValue(row.ParentUUID),
			ScsgUUID:            optionalStringValue(row.ScsgUUID),
			ScsgName:            optionalStringValue(row.ScsgName),
			Fingerprint:         optionalStringValue(row.Fingerprint),
			URI:                 optionalStringValue(row.URI),
			EvalOutcome:         outcome,
			DurationSeconds:     duration,
			ErrorMessage:        optionalStringValue(row.ErrorMessage),
			CreatedAt:           types.StringValue(row.CreatedAt),
			UpdatedAt:           types.StringValue(row.UpdatedAt),
			EvalSummary:         evalSummary,
			BatchSummary:        batchSummary,
		})
	}
	state.TotalCount = types.Int64Value(total)
	state.CountCapped = capped
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func optionalStringValue(opt aisec.Optional[string]) types.String {
	if v, ok := opt.Get(); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func int64Pointer(p *int64) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*p)
}

func boolPointer(p *bool) types.Bool {
	if p == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*p)
}
