package platform

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/cdot65/prisma-airs-go/aisec"
	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	"github.com/cdot65/prisma-airs-go/aisec/iam"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/cdot65/prisma-airs-provider/internal/tfutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const legacyGatewayWorkspacePrivateKey = "legacy_gateway_workspace_v1"

var (
	workspaceScopePattern                                     = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
	workspaceNonBlankPattern                                  = regexp.MustCompile(`\S`)
	_                        resource.ResourceWithConfigure   = &workspaceResource{}
	_                        resource.ResourceWithModifyPlan  = &workspaceResource{}
	_                        resource.ResourceWithImportState = &workspaceResource{}
	_                        resource.ResourceWithMoveState   = &workspaceResource{}
)

type workspaceResource struct {
	client *Client
}

type workspaceModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	ScopeName           types.String `tfsdk:"scope_name"`
	ScopeManagement     types.String `tfsdk:"scope_management"`
	IsDefault           types.Bool   `tfsdk:"is_default"`
	Status              types.String `tfsdk:"status"`
	TSGID               types.String `tfsdk:"tsg_id"`
	CreatedAt           types.String `tfsdk:"created_at"`
	UpdatedAt           types.String `tfsdk:"updated_at"`
	CreatedBy           types.String `tfsdk:"created_by"`
	ScopeOwnershipToken types.String `tfsdk:"scope_ownership_token"`
	ScopeOwned          types.Bool   `tfsdk:"scope_owned"`
	ScopeBindingReady   types.Bool   `tfsdk:"scope_binding_ready"`
	ProvisioningStage   types.String `tfsdk:"provisioning_stage"`
}

type legacyGatewayPrivateData struct {
	Slug string `json:"slug"`
}

func (r *workspaceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (r *workspaceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a top-level Prisma AIRS workspace in the AIRS Workspace Service (/airs/workspace/v1) with dedicated or externally managed SCM IAM scope binding. Workspace Service records are non-deletable (HTTP 405); destroying this resource cleans up owned managed IAM scopes and removes Terraform state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Workspace UUID used across Gateway, Runtime Security, and Red Team. A pending recovery identity may be retained after an uncertain create.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Workspace display name. Mutable in place via PUT without changing the workspace UUID or scope.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(workspaceNonBlankPattern, "Workspace name must not be blank or whitespace-only."),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Optional workspace description. Removing a previously configured value clears it remotely via PUT with null.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(workspaceNonBlankPattern, "Workspace description must not be blank; omit or set null to clear it."),
				},
			},
			"scope_name": schema.StringAttribute{
				Required:      true,
				Description:   "Stable SCM IAM scope name (never its composite display ID).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(workspaceScopePattern, "Use a scope name, never a composite scope ID."),
				},
			},
			"scope_management": schema.StringAttribute{
				Required:      true,
				Description:   "managed creates, binds, and cleans a dedicated SCM IAM scope; external reads an existing scope and never writes IAM.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.OneOf("managed", "external")},
			},
			"is_default": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether this is the tenant default workspace.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Remote workspace lifecycle status.",
			},
			"tsg_id": schema.StringAttribute{
				Computed:      true,
				Description:   "Tenant Service Group ID owning this workspace.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp reported by the AIRS Workspace Service.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "Last update timestamp reported by the AIRS Workspace Service, or null when never updated.",
			},
			"created_by": schema.StringAttribute{
				Computed:      true,
				Description:   "Creator identifier reported by the AIRS Workspace Service.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"scope_ownership_token": schema.StringAttribute{
				Computed:    true,
				Description: "Random correlation token saved before managed IAM scope creation; never a credential or permission grant.",
			},
			"scope_owned": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether Terraform acknowledged dedicated ownership of the SCM IAM scope.",
			},
			"scope_binding_ready": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the SCM IAM scope contains the canonical airs_workspace binding for this workspace UUID. Does not grant access-policy permissions.",
			},
			"provisioning_stage": schema.StringAttribute{
				Computed:    true,
				Description: "Last completed provisioning stage; retained after partial failures so recovery does not replay uncertain POSTs.",
			},
		},
	}
}

func (r *workspaceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, d := product.Client[*Client](req.ProviderData, "platform", "Platform & Workspaces")
	resp.Diagnostics.Append(d...)
	r.client = c
}

func (r *workspaceResource) fail(d *diag.Diagnostics, action string, err error) {
	d.AddError(
		"Workspace "+action+" failed",
		platformError(err)+" Completed identities remain in state when available. Inspect provisioning_stage before retrying; a failed create may require terraform untaint to resume rather than replacement.",
	)
}

func workspaceScopeDescription(token string) string {
	return "Terraform workspace ownership " + token
}

func workspaceInitial(plan workspaceModel) workspaceModel {
	plan.ID = types.StringNull()
	plan.IsDefault = types.BoolNull()
	plan.Status = types.StringNull()
	plan.TSGID = types.StringNull()
	plan.CreatedAt = types.StringNull()
	plan.UpdatedAt = types.StringNull()
	plan.CreatedBy = types.StringNull()
	plan.ScopeOwnershipToken = types.StringNull()
	plan.ScopeOwned = types.BoolValue(false)
	plan.ScopeBindingReady = types.BoolValue(false)
	plan.ProvisioningStage = types.StringValue("initial")
	return plan
}

func workspaceCheckpoint(ctx context.Context, state *tfsdk.State, m workspaceModel, d *diag.Diagnostics) bool {
	d.Append(state.Set(ctx, m)...)
	return !d.HasError()
}

func workspaceApplyRemote(m workspaceModel, remote *gw.WorkspaceServiceWorkspace, applied bool) workspaceModel {
	m.ID = types.StringValue(remote.ID)
	if !applied && remote.Name != "" {
		m.Name = types.StringValue(remote.Name)
	}
	if remote.Description != nil && *remote.Description != "" {
		m.Description = types.StringValue(*remote.Description)
	} else {
		m.Description = types.StringNull()
	}
	m.IsDefault = types.BoolValue(remote.IsDefault)
	status := remote.Status
	if status == "" {
		status = "active"
	}
	m.Status = types.StringValue(status)
	if remote.TSGID != "" {
		m.TSGID = types.StringValue(remote.TSGID)
	}
	if remote.CreatedAt != "" {
		m.CreatedAt = types.StringValue(remote.CreatedAt)
	}
	if remote.UpdatedAt != nil && *remote.UpdatedAt != "" {
		m.UpdatedAt = types.StringValue(*remote.UpdatedAt)
	} else {
		m.UpdatedAt = types.StringNull()
	}
	if remote.CreatedBy != "" {
		m.CreatedBy = types.StringValue(remote.CreatedBy)
	}
	return m
}

func workspaceConfirmIdentity(m workspaceModel, remote *gw.WorkspaceServiceWorkspace, applied bool) error {
	if remote.ID == "" || remote.ID != m.ID.ValueString() {
		return fmt.Errorf("remote workspace ID does not match recorded state")
	}
	if remote.ScopeName != "" && remote.ScopeName != m.ScopeName.ValueString() {
		return fmt.Errorf("remote workspace scope_name does not match recorded relationship")
	}
	if applied && remote.Name != m.Name.ValueString() {
		return fmt.Errorf("remote workspace name was not confirmed after write")
	}
	return nil
}

func readLegacyGatewaySlug(ctx context.Context, getter interface {
	GetKey(context.Context, string) ([]byte, diag.Diagnostics)
}) string {
	if getter == nil {
		return ""
	}
	raw, diags := getter.GetKey(ctx, legacyGatewayWorkspacePrivateKey)
	if diags.HasError() || len(raw) == 0 {
		return ""
	}
	var data legacyGatewayPrivateData
	if err := json.Unmarshal(raw, &data); err != nil {
		return ""
	}
	return data.Slug
}

func (r *workspaceResource) recoverScope(ctx context.Context, m workspaceModel, d *diag.Diagnostics) (workspaceModel, bool) {
	scopeName := m.ScopeName.ValueString()
	scope, err := r.client.IAM.Scopes.Get(ctx, scopeName)
	if aisec.IsNotFound(err) {
		return m, false
	}
	if err != nil {
		r.fail(d, "uncertain scope lookup", err)
		return m, false
	}
	token := m.ScopeOwnershipToken.ValueString()
	if token == "" || scope.Description != workspaceScopeDescription(token) {
		d.AddError("Scope creation outcome cannot be owned", "The IAM scope does not match the retained creation token. No IAM writes are permitted; resolve the name collision explicitly.")
		return m, false
	}
	if !dedicatedScope(scope, scopeName, "", "", r.client.TSGID, false, d) {
		return m, false
	}
	m.ScopeOwned = types.BoolValue(true)
	m.ProvisioningStage = types.StringValue("scope_ready")
	return m, true
}

func (r *workspaceResource) findScopeWorkspace(ctx context.Context, scopeName string) (*gw.WorkspaceServiceWorkspace, error) {
	const pageSize = 100
	offset := 0
	var matches []gw.WorkspaceServiceWorkspace
	for {
		page, err := r.client.Workspaces.List(ctx, gw.WorkspaceServiceListOptions{Limit: pageSize, Offset: offset})
		if err != nil {
			return nil, err
		}
		for _, ws := range page.Workspaces {
			if ws.ScopeName == scopeName {
				matches = append(matches, ws)
			}
		}
		offset += len(page.Workspaces)
		if len(page.Workspaces) == 0 || (page.TotalCount > 0 && offset >= page.TotalCount) || (page.TotalCount == 0 && len(page.Workspaces) < pageSize) {
			break
		}
	}
	if len(matches) == 1 {
		return &matches[0], nil
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("multiple workspaces found for scope %q", scopeName)
	}
	return nil, nil
}

func (r *workspaceResource) reconcileWorkspace(ctx context.Context, m workspaceModel, d *diag.Diagnostics) (workspaceModel, bool) {
	found, err := r.findScopeWorkspace(ctx, m.ScopeName.ValueString())
	if err != nil {
		r.fail(d, "partial-create reconciliation", err)
		return m, false
	}
	if found == nil {
		d.AddError("Workspace creation outcome is unresolved", "No unique workspace matched the recorded scope_name. The POST is not replayed and any owned scope is retained. Recover the exact UUID with import after verifying the remote outcome.")
		return m, false
	}
	m.ID = types.StringValue(found.ID)
	m.ProvisioningStage = types.StringValue("workspace_created")
	return m, true
}

func (r *workspaceResource) bindScope(ctx context.Context, m workspaceModel, legacySlug string, d *diag.Diagnostics) (workspaceModel, bool) {
	name := m.ScopeName.ValueString()
	id := m.ID.ValueString()
	scope, err := r.client.IAM.Scopes.Get(ctx, name)
	if err != nil {
		r.fail(d, "scope binding preflight", err)
		return m, false
	}
	if m.ScopeOwned.ValueBool() {
		if !dedicatedScope(scope, name, id, legacySlug, r.client.TSGID, false, d) {
			return m, false
		}
		if !hasCanonicalWorkspaceBinding(scope.Resources, id) {
			if _, err = r.client.IAM.Scopes.BindWorkspace(ctx, name, id); err != nil {
				r.fail(d, "scope binding", err)
				return m, false
			}
			scope, err = r.client.IAM.Scopes.Get(ctx, name)
			if err != nil {
				r.fail(d, "scope binding confirmation", err)
				return m, false
			}
		}
		if !dedicatedScope(scope, name, id, legacySlug, r.client.TSGID, true, d) {
			return m, false
		}
	} else if scope.Name != name || scope.TSGID != r.client.TSGID {
		d.AddError("Unexpected external IAM scope", "The external IAM scope name and tenant must match the configured provider.")
		return m, false
	}
	m.ScopeBindingReady = types.BoolValue(hasCanonicalWorkspaceBinding(scope.Resources, id))
	return m, true
}

func (r *workspaceResource) provision(ctx context.Context, m workspaceModel, legacySlug string, state *tfsdk.State, d *diag.Diagnostics, applied bool) (workspaceModel, bool) {
	stage := m.ProvisioningStage.ValueString()
	if stage == "scope_create_uncertain" {
		var ok bool
		m, ok = r.recoverScope(ctx, m, d)
		if !ok {
			if !d.HasError() {
				d.AddError("Scope creation outcome is unresolved", "The uncertain scope POST is not replayed. Its ownership token remains in state; confirm the remote outcome before continuing.")
			}
			return m, false
		}
		if !workspaceCheckpoint(ctx, state, m, d) {
			return m, false
		}
		stage = m.ProvisioningStage.ValueString()
	}
	if stage == "workspace_create_uncertain" {
		var ok bool
		m, ok = r.reconcileWorkspace(ctx, m, d)
		if !workspaceCheckpoint(ctx, state, m, d) || !ok {
			return m, false
		}
		stage = m.ProvisioningStage.ValueString()
	}
	if stage == "scope_ready" {
		m.ProvisioningStage = types.StringValue("workspace_create_uncertain")
		if !workspaceCheckpoint(ctx, state, m, d) {
			return m, false
		}
		createReq := gw.WorkspaceServiceCreateRequest{
			Name:      m.Name.ValueString(),
			ScopeName: m.ScopeName.ValueString(),
		}
		if !m.Description.IsNull() && !m.Description.IsUnknown() {
			createReq.Description = aisec.Value(m.Description.ValueString())
		}
		created, err := r.client.Workspaces.Create(ctx, createReq)
		if err != nil {
			if tfutil.IsRejected(err) {
				m.ProvisioningStage = types.StringValue("scope_ready")
				workspaceCheckpoint(ctx, state, m, d)
			}
			r.fail(d, "creation", err)
			return m, false
		}
		m.ID = types.StringValue(created.ID)
		m.ProvisioningStage = types.StringValue("workspace_created")
		if !workspaceCheckpoint(ctx, state, m, d) {
			return m, false
		}
	}
	var ok bool
	m, ok = r.bindScope(ctx, m, legacySlug, d)
	if !ok {
		return m, false
	}
	if !workspaceCheckpoint(ctx, state, m, d) {
		return m, false
	}
	remote, err := r.client.Workspaces.Get(ctx, m.ID.ValueString())
	if err != nil {
		r.fail(d, "read after provisioning", err)
		return m, false
	}
	if err = workspaceConfirmIdentity(m, remote, applied); err != nil {
		d.AddError("Workspace identity confirmation failed", err.Error())
		return m, false
	}
	m = workspaceApplyRemote(m, remote, applied)
	m.ProvisioningStage = types.StringValue("ready")
	return m, workspaceCheckpoint(ctx, state, m, d)
}

func (r *workspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var plan workspaceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	m := workspaceInitial(plan)
	scopeName := m.ScopeName.ValueString()
	managed := m.ScopeManagement.ValueString() == "managed"
	existing, err := r.client.IAM.Scopes.Get(ctx, scopeName)
	if managed {
		if err == nil {
			resp.Diagnostics.AddError("IAM scope already exists", "Use a unique scope_name or explicitly import the dedicated scope/workspace relationship. Existing scopes are never automatically adopted.")
			return
		}
		if !aisec.IsNotFound(err) {
			r.fail(&resp.Diagnostics, "scope preflight", err)
			return
		}
		tokenBytes := make([]byte, 16)
		if _, err = rand.Read(tokenBytes); err != nil {
			r.fail(&resp.Diagnostics, "scope intent", err)
			return
		}
		token := hex.EncodeToString(tokenBytes)
		m.ScopeOwnershipToken = types.StringValue(token)
		m.ID = types.StringValue("pending:" + scopeName)
		m.ProvisioningStage = types.StringValue("scope_create_uncertain")
		if !workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics) {
			return
		}
		receipt, err := r.client.IAM.Scopes.Create(ctx, iam.IAMScopeCreateInput{
			Name:        scopeName,
			Description: workspaceScopeDescription(token),
		})
		if err != nil {
			if tfutil.IsRejected(err) {
				resp.State.RemoveResource(ctx)
			}
			r.fail(&resp.Diagnostics, "scope creation", err)
			return
		}
		if !dedicatedScope(receipt, scopeName, "", "", r.client.TSGID, false, &resp.Diagnostics) {
			return
		}
		m.ScopeOwned = types.BoolValue(true)
	} else {
		if err != nil {
			r.fail(&resp.Diagnostics, "external scope read", err)
			return
		}
		if existing.Name != scopeName || existing.TSGID != r.client.TSGID {
			resp.Diagnostics.AddError("Unexpected external IAM scope", "The external IAM scope name and tenant must match the configured provider.")
			return
		}
		m.ID = types.StringValue("pending:" + scopeName)
	}
	m.ProvisioningStage = types.StringValue("scope_ready")
	if !workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics) {
		return
	}
	r.provision(ctx, m, "", &resp.State, &resp.Diagnostics, true)
}

func (r *workspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var m workspaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.ProvisioningStage.ValueString() == "scope_create_uncertain" {
		if recovered, ok := r.recoverScope(ctx, m, &resp.Diagnostics); ok {
			workspaceCheckpoint(ctx, &resp.State, recovered, &resp.Diagnostics)
		}
		return
	}
	if strings.HasPrefix(m.ID.ValueString(), "pending:") {
		if m.ProvisioningStage.ValueString() == "workspace_create_uncertain" {
			if recovered, ok := r.reconcileWorkspace(ctx, m, &resp.Diagnostics); ok {
				workspaceCheckpoint(ctx, &resp.State, recovered, &resp.Diagnostics)
			}
		}
		return
	}
	legacySlug := readLegacyGatewaySlug(ctx, req.Private)
	remote, err := r.client.Workspaces.Get(ctx, m.ID.ValueString())
	if aisec.IsNotFound(err) {
		if m.ScopeOwned.ValueBool() {
			m.Status = types.StringValue("missing")
			m.ProvisioningStage = types.StringValue("workspace_missing")
			workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		r.fail(&resp.Diagnostics, "refresh", err)
		return
	}
	if err = workspaceConfirmIdentity(m, remote, false); err != nil {
		resp.Diagnostics.AddError("Workspace identity confirmation failed", err.Error())
		return
	}
	m = workspaceApplyRemote(m, remote, false)

	scopeName := m.ScopeName.ValueString()
	scope, err := r.client.IAM.Scopes.Get(ctx, scopeName)
	if aisec.IsNotFound(err) {
		m.ProvisioningStage = types.StringValue("scope_missing")
		m.ScopeBindingReady = types.BoolValue(false)
		if !m.ScopeOwned.ValueBool() {
			resp.Diagnostics.AddWarning("External IAM scope is missing", "The workspace remains tracked at its existing UUID. Restore the externally managed scope before applying updates; Terraform will not replace the workspace or write IAM.")
		}
	} else if err != nil {
		r.fail(&resp.Diagnostics, "scope refresh", err)
		return
	} else {
		if scope.Name != scopeName || scope.TSGID != r.client.TSGID {
			resp.Diagnostics.AddError("Unexpected IAM scope identity", "Returned IAM scope name and tenant differ from recorded ownership.")
			return
		}
		if m.ScopeOwned.ValueBool() && !dedicatedScope(scope, scopeName, m.ID.ValueString(), legacySlug, r.client.TSGID, false, &resp.Diagnostics) {
			return
		}
		bound := hasCanonicalWorkspaceBinding(scope.Resources, m.ID.ValueString())
		m.ScopeBindingReady = types.BoolValue(bound)
		if m.ProvisioningStage.ValueString() == "scope_missing" {
			m.ProvisioningStage = types.StringValue("ready")
		}
		if m.ScopeOwned.ValueBool() && !bound {
			m.ProvisioningStage = types.StringValue("workspace_created")
		}
	}
	workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics)
}

func (r *workspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var plan, old workspaceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	legacySlug := readLegacyGatewaySlug(ctx, req.Private)
	m := copyWorkspaceComputed(plan, old)
	baseline := old
	if old.ProvisioningStage.ValueString() != "ready" {
		resume := old
		if stage := old.ProvisioningStage.ValueString(); stage == "scope_ready" || stage == "scope_create_uncertain" {
			resume = m
		}
		recovered, ok := r.provision(ctx, resume, legacySlug, &resp.State, &resp.Diagnostics, false)
		if !ok {
			return
		}
		baseline = recovered
		m = copyWorkspaceComputed(plan, recovered)
	}
	if !m.Name.Equal(baseline.Name) || !m.Description.Equal(baseline.Description) {
		updReq := gw.WorkspaceServiceUpdateRequest{
			Name:        m.Name.ValueString(),
			Description: aisec.Null[string](),
		}
		if !m.Description.IsNull() && !m.Description.IsUnknown() {
			updReq.Description = aisec.Value(m.Description.ValueString())
		}
		if _, err := r.client.Workspaces.Update(ctx, m.ID.ValueString(), updReq); err != nil {
			r.fail(&resp.Diagnostics, "update", err)
			return
		}
	}
	remote, err := r.client.Workspaces.Get(ctx, m.ID.ValueString())
	if err != nil {
		r.fail(&resp.Diagnostics, "read after update", err)
		return
	}
	if err = workspaceConfirmIdentity(m, remote, true); err != nil {
		resp.Diagnostics.AddError("Workspace identity confirmation failed", err.Error())
		return
	}
	if m.Description.IsNull() && remote.Description != nil && *remote.Description != "" {
		resp.Diagnostics.AddError("Workspace description clearing was not confirmed", "The AIRS Workspace Service still reports a non-empty description after PUT with description: null.")
		return
	}
	m = workspaceApplyRemote(m, remote, true)
	m.ProvisioningStage = types.StringValue("ready")
	workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics)
}

func (r *workspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var m workspaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.ProvisioningStage.ValueString() == "scope_create_uncertain" {
		recovered, ok := r.recoverScope(ctx, m, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		if !ok {
			resp.State.RemoveResource(ctx)
			return
		}
		m = recovered
		if !workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics) {
			return
		}
	}
	if m.ProvisioningStage.ValueString() == "workspace_create_uncertain" {
		recovered, ok := r.reconcileWorkspace(ctx, m, &resp.Diagnostics)
		m = recovered
		if !ok || !workspaceCheckpoint(ctx, &resp.State, m, &resp.Diagnostics) {
			return
		}
	}

	legacySlug := readLegacyGatewaySlug(ctx, req.Private)
	id := m.ID.ValueString()
	hasWorkspace := id != "" && !strings.HasPrefix(id, "pending:")

	if m.ScopeOwned.ValueBool() {
		scopeName := m.ScopeName.ValueString()
		scope, err := r.client.IAM.Scopes.Get(ctx, scopeName)
		if !aisec.IsNotFound(err) {
			if err != nil {
				r.fail(&resp.Diagnostics, "scope cleanup preflight", err)
				return
			}
			if !dedicatedScope(scope, scopeName, id, legacySlug, r.client.TSGID, false, &resp.Diagnostics) {
				return
			}
			if hasWorkspace && hasCanonicalWorkspaceBinding(scope.Resources, id) {
				if _, err = r.client.IAM.Scopes.UnbindWorkspace(ctx, scopeName, id); err != nil {
					r.fail(&resp.Diagnostics, "scope unbinding", err)
					return
				}
			}
			if legacySlug != "" && hasLegacyWorkspaceBinding(scope.Resources, legacySlug) {
				if _, err = r.client.IAM.Scopes.UnbindResource(ctx, scopeName, iam.IAMScopeResourceType("workspace"), legacySlug); err != nil {
					r.fail(&resp.Diagnostics, "legacy scope unbinding", err)
					return
				}
			}
			if err = r.client.IAM.Scopes.Delete(ctx, scopeName); err != nil && !aisec.IsNotFound(err) {
				r.fail(&resp.Diagnostics, "scope cleanup", err)
				return
			}
		}
		_, err = r.client.IAM.Scopes.Get(ctx, scopeName)
		if !aisec.IsNotFound(err) {
			if err == nil {
				err = fmt.Errorf("scope remains present after delete")
			}
			r.fail(&resp.Diagnostics, "scope cleanup confirmation", err)
			return
		}
	}

	resp.State.RemoveResource(ctx)
	if hasWorkspace {
		scopeNote := "The externally managed IAM scope was left untouched."
		if m.ScopeOwned.ValueBool() {
			scopeNote = fmt.Sprintf("The Terraform-owned dedicated IAM scope %q has been unbound and deleted.", m.ScopeName.ValueString())
		}
		resp.Diagnostics.AddWarning(
			"Remote AIRS workspace retained (non-deletable)",
			fmt.Sprintf("Workspace %q (%s) was removed from Terraform state. The AIRS Workspace Service does not support hard-delete (DELETE returns HTTP 405 Method Not Allowed), so the remote workspace record remains in tenant %s. %s",
				m.Name.ValueString(), id, r.client.TSGID, scopeNote),
		)
	}
}

func copyWorkspaceComputed(plan, src workspaceModel) workspaceModel {
	plan.ID = src.ID
	plan.IsDefault = src.IsDefault
	plan.Status = src.Status
	plan.TSGID = src.TSGID
	plan.CreatedAt = src.CreatedAt
	plan.UpdatedAt = src.UpdatedAt
	plan.CreatedBy = src.CreatedBy
	plan.ScopeOwnershipToken = src.ScopeOwnershipToken
	plan.ScopeOwned = src.ScopeOwned
	plan.ScopeBindingReady = src.ScopeBindingReady
	plan.ProvisioningStage = src.ProvisioningStage
	return plan
}
