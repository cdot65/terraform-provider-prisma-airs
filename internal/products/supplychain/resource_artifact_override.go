package supplychain

import (
	"context"
	"strings"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	msschema "github.com/cdot65/prisma-airs-go/aisec/modelsecurity/schema"
	"github.com/cdot65/prisma-airs-provider/internal/tfutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &supplyChainArtifactOverrideResource{}
	_ resource.ResourceWithConfigure   = &supplyChainArtifactOverrideResource{}
	_ resource.ResourceWithImportState = &supplyChainArtifactOverrideResource{}
)

// NewSupplyChainArtifactOverrideResource registers prisma-airs_supply_chain_artifact_override.
func NewSupplyChainArtifactOverrideResource() resource.Resource {
	return &supplyChainArtifactOverrideResource{}
}

type supplyChainArtifactOverrideResource struct {
	client *modelsecurity.Client
}

type SupplyChainArtifactOverrideResourceModel struct {
	ID               types.String `tfsdk:"id"`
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

func (r *supplyChainArtifactOverrideResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_supply_chain_artifact_override"
}

func (r *supplyChainArtifactOverrideResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a GA Supply Chain artifact trust override (for example allowing a verified skill fingerprint). Overrides are immutable after creation; edits replace the override.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Terraform resource ID (same as uuid).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"uuid": schema.StringAttribute{
				Computed:      true,
				Description:   "Artifact override UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"tsg_id": schema.StringAttribute{
				Computed:      true,
				Description:   "Tenant Service Group ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"artifact_name": schema.StringAttribute{
				Required:      true,
				Description:   "Trusted artifact name. Changing this attribute replaces the override.",
				Validators:    []validator.String{stringvalidator.LengthBetween(1, 256)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"artifact_type": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("SKILL"),
				Description:   "Artifact type (currently SKILL). Changing this attribute replaces the override.",
				Validators:    []validator.String{stringvalidator.OneOf("SKILL")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"fingerprint": schema.StringAttribute{
				Required:      true,
				Description:   "Exact 64-character lowercase hex SHA-256 fingerprint of the artifact.",
				Validators:    []validator.String{stringvalidator.RegexMatches(fingerprintRegex, "Must be 64 lowercase hexadecimal characters.")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"decision": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("ALLOW"),
				Description:   "Override decision (ALLOW). Changing this attribute replaces the override.",
				Validators:    []validator.String{stringvalidator.OneOf("ALLOW")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"trusted_by": schema.StringAttribute{
				Required:      true,
				Description:   "Identity recording trust in this artifact.",
				Validators:    []validator.String{stringvalidator.LengthBetween(1, 256)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"reason": schema.StringAttribute{
				Optional:      true,
				Description:   "Optional justification for trusting the artifact.",
				Validators:    []validator.String{stringvalidator.LengthAtMost(1024)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"original_scan_uuid": schema.StringAttribute{
				Optional:      true,
				Description:   "Optional UUID of the scan that originally identified the artifact.",
				Validators:    uuidValidators(),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"created_by": schema.StringAttribute{
				Computed:      true,
				Description:   "Principal that created the override.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"version": schema.Int64Attribute{
				Computed:    true,
				Description: "Server revision number of the override.",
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
		},
	}
}

func (r *supplyChainArtifactOverrideResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *supplyChainArtifactOverrideResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SupplyChainArtifactOverrideResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := msschema.ArtifactOverrideCreateRequest{
		ArtifactName: plan.ArtifactName.ValueString(),
		ArtifactType: plan.ArtifactType.ValueString(),
		Fingerprint:  plan.Fingerprint.ValueString(),
		Decision:     msschema.OverrideDecision(plan.Decision.ValueString()),
		TrustedBy:    plan.TrustedBy.ValueString(),
	}
	if !plan.Reason.IsNull() && !plan.Reason.IsUnknown() {
		createReq.Reason = aisec.Value(plan.Reason.ValueString())
	}
	if !plan.OriginalScanUUID.IsNull() && !plan.OriginalScanUUID.IsUnknown() {
		createReq.OriginalScanUUID = aisec.Value(plan.OriginalScanUUID.ValueString())
	}

	override, err := r.client.ArtifactOverrides.Create(ctx, createReq)
	if err != nil {
		if tfutil.OutcomeUnknown(err) {
			if items, listErr := r.client.ArtifactOverrides.ListAll(ctx, modelsecurity.ArtifactOverrideListOpts{
				ArtifactType: plan.ArtifactType.ValueString(),
				Fingerprint:  plan.Fingerprint.ValueString(),
			}, aisec.CollectOptions{Limit: 100}); listErr == nil && len(items) == 1 {
				mapArtifactOverrideToState(&items[0], &plan)
				resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			}
		}
		resp.Diagnostics.AddError("Failed to create supply chain artifact override", modelSecError(err))
		return
	}

	mapArtifactOverrideToState(override, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *supplyChainArtifactOverrideResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SupplyChainArtifactOverrideResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	override, err := r.client.ArtifactOverrides.Get(ctx, state.UUID.ValueString())
	if err != nil {
		if tfutil.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read supply chain artifact override", modelSecError(err))
		return
	}

	mapArtifactOverrideToState(override, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *supplyChainArtifactOverrideResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Artifact override update is unsupported", "Supply Chain artifact overrides are immutable after creation; changes require replacement.")
}

func (r *supplyChainArtifactOverrideResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SupplyChainArtifactOverrideResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.ArtifactOverrides.Delete(ctx, state.UUID.ValueString())
	tfutil.FinishDelete(ctx, modelSecSafeError(err), "supply chain artifact override", func(ctx context.Context) (bool, error) {
		_, getErr := r.client.ArtifactOverrides.Get(ctx, state.UUID.ValueString())
		if tfutil.IsNotFound(getErr) {
			return true, nil
		}
		return false, modelSecSafeError(getErr)
	}, &resp.Diagnostics)
}

func (r *supplyChainArtifactOverrideResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !aisec.IsValidUUID(req.ID) {
		resp.Diagnostics.AddError("Invalid artifact override ID", "Supply a valid UUID when importing prisma-airs_supply_chain_artifact_override.")
		return
	}

	override, err := r.client.ArtifactOverrides.Get(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to import supply chain artifact override", modelSecError(err))
		return
	}

	var state SupplyChainArtifactOverrideResourceModel
	mapArtifactOverrideToState(override, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func mapArtifactOverrideToState(o *msschema.ArtifactOverrideResponse, state *SupplyChainArtifactOverrideResourceModel) {
	state.ID = types.StringValue(o.UUID)
	state.UUID = types.StringValue(o.UUID)
	state.TSGID = types.StringValue(o.TSGID)
	state.ArtifactName = types.StringValue(o.ArtifactName)
	state.ArtifactType = types.StringValue(o.ArtifactType)
	state.Fingerprint = types.StringValue(o.Fingerprint)
	state.Decision = types.StringValue(string(o.Decision))
	state.TrustedBy = types.StringValue(o.TrustedBy)
	state.CreatedBy = types.StringValue(o.CreatedBy)
	state.Version = types.Int64Value(o.Version)
	state.CreatedAt = types.StringValue(o.CreatedAt)
	state.UpdatedAt = types.StringValue(o.UpdatedAt)

	// The API canonicalizes an empty optional reason to null. Preserve an
	// explicitly configured empty string so plan/apply remains consistent.
	if o.Reason != nil || state.Reason.IsNull() || state.Reason.IsUnknown() || state.Reason.ValueString() != "" {
		state.Reason = stringPointer(o.Reason)
	}
	if o.OriginalScanUUID == nil || state.OriginalScanUUID.IsNull() || state.OriginalScanUUID.IsUnknown() || !strings.EqualFold(state.OriginalScanUUID.ValueString(), *o.OriginalScanUUID) {
		state.OriginalScanUUID = stringPointer(o.OriginalScanUUID)
	}
}
