# Release Notes

## v0.14.1 — Gateway workspace settings companion resource (2026-12-17)

- **Add `prisma-airs_gateway_workspace_settings`:** Manages AI Gateway-only workspace settings (`defaults.metadata`, `defaults.config_id`, `icon`, workspace-level `rate_limits`, and `usage_limits`) and exports Gateway's `slug` for any parent workspace created by `prisma-airs_workspace` (`workspace_id = prisma-airs_workspace.<name>.id`). Destroying `prisma-airs_gateway_workspace_settings` clears only its managed settings without archiving the workspace or modifying IAM scopes. Closes `#95`.
- **Clearer `moved {}` migration guidance:** When moving state from deprecated `prisma-airs_gateway_workspace` to `prisma-airs_workspace` with Gateway-only settings present, the migration warning now points directly to `prisma-airs_gateway_workspace_settings` with the exact `terraform import` command.
- **Automated deprecation schema-parity guard:** Add `TestDeprecatedTypesHaveReplacementSchemaParity` in CI so no resource or data source can be marked deprecated unless 100% of its configurable and exported attributes are accounted for across non-deprecated replacements or companion resources.

## v0.14.0 — Parent workspaces, workspace scoping, and Supply Chain GA (2026-12-17)

- **Go SDK v0.10.0 & zero-breakage state upgrade:** Adopt published `prisma-airs-go v0.10.0` (including Windows-safe `resource_prn.go`), enable `WithoutResponseDefaults: true` across all SDK clients for drift-accurate decoding, and adopt `aisec.ClassifyOutcome` (`IsRejected` / `OutcomeUnknown`) across create and delete verification. Locked v0.13.0 `UpgradeResourceState` fixtures confirm existing state loads cleanly.
- **Platform & Workspaces (top-level product module):**
  - Add `prisma-airs_workspace`, `data.prisma-airs_workspace`, and `data.prisma-airs_workspaces` backed by the AIRS Workspace Service (`/airs/workspace/v1`) and canonical SCM IAM scope bindings (`airs_workspace`), with `ResourceWithMoveState` (`moved {}`) for zero-downtime migration from deprecated `prisma-airs_gateway_workspace`.
  - Add `prisma-airs_iam_access_policy` and `data.prisma-airs_iam_access_policies` for standalone SCM IAM role assignments on workspace scopes, tenant root, or explicit PRNs.
  - Promote `workspace_service_endpoint` (`PANW_WORKSPACE_SERVICE_ENDPOINT`) and `iam_endpoint` (`PANW_IAM_ENDPOINT`) to top-level provider attributes while retaining deprecated `gateway.iam_endpoint` with conflict detection.
- **Workspace scoping across Gateway, Runtime Security, and Red Teaming:**
  - Wire strict UUID `WithWorkspace` routing across all AI Gateway control-plane resources and data sources with `<workspace_id>/<id>` import support.
  - Add optional `workspace_id` to Runtime (`security_profile`, `custom_topic`, `api_key`, `customer_app`) and Red Team (`target`, `adapter`, `custom_prompt_set`, and adapter data sources) resources using SCM IAM `scope_name` (`prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`): new creates require `workspace_id` at plan time, existing unscoped v0.13.0 state is grandfathered without forced replacement, and in-place adoption is supported (`null -> workspace_default` for Runtime, `null -> <scope_name>` for Red Team).
  - Validate that directional `prisma-airs_runtime_security_profile` configurations set `content_type_mode = "per_content_type"`, and serialize omitted direction blocks cleanly on create without post-apply drift.
- **AI Gateway enhancements:**
  - Add `prisma-airs_gateway_egress_allowlist` and `data.prisma-airs_gateway_egress_allowlists`.
  - Add clearable `tags` and `tags` list filters on `integration`, `mcp_integration`, and `mcp_server`.
  - Add optional caller-chosen immutable `slug` on `prisma-airs_gateway_provider` and `prisma-airs_gateway_integration` (closing `#71`).
- **AI Supply Chain Security GA & Model Security delineation:**
  - Add `prisma-airs_supply_chain_model_security_group` implementing `ResourceWithMoveState` (`moved {}`) from deprecated `prisma-airs_supply_chain_security_group` with zero diff and zero remote calls.
  - Add unified Supply Chain Security Group resources `prisma-airs_supply_chain_group`, `prisma-airs_supply_chain_group_rule` (capturing and restoring `original_state` on destroy), `data.prisma-airs_supply_chain_groups`, and `data.prisma-airs_supply_chain_group_rule_instances`.
  - Add GA Agent/Skill Artifact resources `prisma-airs_supply_chain_artifact_override`, `data.prisma-airs_supply_chain_artifact_overrides`, `data.prisma-airs_supply_chain_artifacts`, and `data.prisma-airs_supply_chain_artifact_scans`, plus optional `artifact_type`, `generation`, `source_type`, and `search_query` filters on `data.prisma-airs_supply_chain_security_rules`.
  - Retain legacy AgentGuard preview `prisma-airs_supply_chain_skill_scanning_*` resources and data sources intact.
- See the [v0.13.0 → v0.14.0 migration guide](../guides/migration.md) for declarative `moved {}` examples and workspace adoption steps.

## v0.13.0 — Directional Runtime security profiles (2026-10-09)

- Adopt published Go SDK v0.9.0 and configure prompt, response, tool-call, and tool-response protections independently with native HCL.
- Add detector severities, confidence overrides, source-code detection, shared full-conversation inspection, and computed DLP tenant metadata to the legacy and directional interfaces.
- Preserve explicit false, omitted/null/empty values, future extensions, and unrelated directions across edits using persisted policy snapshots and identity-aware merging. Diagnose ambiguous or unsupported removals before mutation.
- Keep existing legacy HCL and state readable, including imported toxic-content category policies with empty actions. Policy edits retain the Terraform address while tracking new revision UUIDs.
- Document actual live create, refresh, import, edit, detector removal, remote drift, repair, and cleanup receipts in [directional profile verification](../development/directional-profile-verification.md). Legacy live tests also pass.

## v0.12.0 — Adapter ownership and adoption fidelity

- Add Red Team adapter resources, single/list discovery, and adapter-backed targets using existing Go SDK v0.8.1.
- Save adapter drafts without execution by default; activate explicitly through an existing Network Broker. Preserve stored adapter secrets using null values while retaining the complete key inventory.
- Recover observable target payloads and OAuth templates on import. Permit safe no-op adoption without unavailable credentials and reject incomplete or masked writes.
- Preserve observed empty toxic-content/category actions and streaming stop strings during adoption. Fix Gateway native-null import and repeated refresh without suppressing real drift.
- Add getting-started examples and real sanitized disposable-run evidence. Independent Codex Standards and Spec review passed after the target write-safety findings were repaired.

## v0.11.0 — Gateway provider-family discovery

- Add the read-only `prisma-airs_gateway_ai_providers` data source using Go SDK v0.8.1.
- Expose safe catalog metadata and active provider-family UUIDs as `ids_by_slug`, with duplicate and empty identity checks.
- Resolve OpenAI and Anthropic UUIDs in Terraform instead of requiring users to copy them.
- Publish complete GPT and Claude Opus configuration and read-only discovery guides, with actual sanitized catalog and inference evidence.
- Retain existing resource schemas and state compatibility.

## v0.10.0 — Gateway workspaces and Skill Scanning

### Skill Scanning

- Adopt published Go SDK v0.8.1, adding three Skill Scanning resources and nine data sources under AI Supply Chain Security.
- Manage tenant instance configuration, individual policy-rule state, and trusted fingerprints through native HCL.
- Keep rule identities stable, restore captured policy baselines on destroy, replace immutable trust overrides, and independently confirm deletion.
- Add explicit Skill Scanning bases under `supply_chain`; invalid settings affect only Skill Scanning usage.
- Use a true write-only authorization-code input with a nonsecret change version (Terraform 1.11+); redact upstream error bodies and retain identities for recovery.
- Read scans, findings, chains, and nullable statistics as native Terraform objects. Scan execution/uploads/CSV remain SDK/CLI operations.

### Gateway workspaces

- Coordinate dedicated IAM scope creation, workspace creation and slug binding. Destroy archives the workspace before deleting and confirming the owned scope.
- Add explicit managed/external scope modes, metadata-only workspace discovery, import/adoption, partial-failure checkpoints and read-only archive replacement planning.
- Expose native defaults and policy fields; clear removed managed settings and retain unconfigured settings. Support one usage policy per workspace, matching live service behavior.
- Add Gateway IAM endpoint configuration; keep role grants, membership and operational inference outside this release.

## v0.9.0 — AI Gateway management (2026-10-03)

- Add 15 Gateway resources and 13 safe metadata data sources, with organization/workspace ownership and explicit service/user key routes.
- Introduce optional `gateway` data/admin endpoint settings using shared OAuth defaults.
- Use native HCL routing/configuration objects; reject embedded routing credentials, preserve whole documents and field changes, and track version IDs separately from resource IDs.
- Manage individual integration workspace bindings without replacing other workspace access.
- Preserve sensitive desired inputs and one-time outputs; verify deletion and deployment archival. Workspaces, IAM, scans, inference, counter resets and automatic credential rotation remain external.
- Publish exact Registry schemas, workflow and complete examples from the product catalog.


## v0.8.0 — Product modules and configuration (2026-10-02)

- **Breaking:** identify Runtime Security and Supply Chain Security resources and data sources with product prefixes. Red Teaming names remain unchanged. Follow the [state migration guide](../guides/migration.md) before upgrading.
- **Breaking:** move endpoint overrides into `runtime`, `red_team`, and `supply_chain` blocks. Shared OAuth credentials and existing endpoint environment variables remain supported.
- Own registration, SDK clients, lifecycle code, and guide metadata within each product module. Generate navigation, reference coverage, and Registry subcategories from the same catalog.
- Show AI Gateway as not yet implemented; Gateway configuration and functionality are the next milestone.
- Preserve native HCL, profile revision diffs, import-only customer apps, sensitive state, and archive/deletion semantics.

## v0.7.0 — SDK upgrade, native HCL, and Docusaurus (2026-10-02)

- Rebuild documentation with Docusaurus and the shared AIRS Harness design, native HCL examples, exact provider schemas, migration guidance, and desktop/tablet/mobile browser and pixel checks.

- Pin published `prisma-airs-go` v0.6.1; correct typed missing/error handling, verified deletes, Model Security tombstones, and prompt-set archival.
- Track security profiles by logical name and highest numeric revision. Policy edits update the existing Terraform address with a new service UUID; rename leaves the previous name unmanaged. Destroy removes all history under the current name.
- **Breaking:** replace target JSON inputs with native HCL connection/authentication blocks. Preserve desired payloads and sensitive credentials; expose computed service discriminators. Databricks uses STREAMING; REST/STREAMING transports use the CUSTOM discriminator. Removing authentication requires replacement.
- **Breaking:** remove unsupported prompt-set `properties`; immutable key creation settings and Model Security source changes require replacement.
- **Breaking:** deployment-profile `profile_id`, `auth_code` and `details` are sensitive; outputs referencing them must set `sensitive = true`. Customer apps reject unsupported renames and explicit empty metadata. Custom topics reject empty descriptions, and clearing a prompt-set description plans replacement. Native provider connection changes plan replacement. DLP policy entries require nonempty `log_severity`, matching the live API.
- Verify API-key one-time secret preservation and import limitations, app/key cascading cleanup, and import-only customer-app behavior.
- Customer-app updates use the published SDK v0.6.1 deployment-code resolution fix. Provider and SDK version numbers are independent.

## v0.6.3 — Read-After-Write, Update Topic Resolution

- Fix: `Create` and `Update` now read back the full profile via `GetByID` — resolves "inconsistent result after apply" errors for `app_protection`, `database_security`, and `member.version` fields
- Fix: `resolveTopicRefs()` now runs on `Update` (was only on `Create`) — topics no longer become `null` after profile updates
- Update Truffles Agent example to match production config (`app_protection`, `database_security`, `member.version`)

## v0.6.2 — Auto-Resolve Topic Names

- **Feature:** Security profiles now auto-resolve `topic_name` to `topic_id` and `revision` via the Topics API before create/update — users no longer need to specify `topic_id` manually
- Error with actionable message if a referenced topic name doesn't exist

## v0.6.1 — SDK v0.4.1, Bool Serialization Fix

- Upgrade `prisma-airs-go` SDK to v0.4.1
- Fix: `bool` attributes set to `false` (e.g., `mask_data_in_storage = false`) are now correctly sent to the API instead of being silently dropped
- Fix: `slack_moderation` example uses `default_url_category` instead of `block_url_category` to match production profile
- Update example version constraint to `~> 0.6`

## v0.6.0 — SDK v0.4.0, New Security Profile Fields, .env Support

- Upgrade `prisma-airs-go` SDK to v0.4.0 (`aisec/management` + `aisec/scan` consolidated into `aisec/runtime`)
- **New schema fields** for `prisma-airs_security_profile`:
    - `app_protection.default_url_category` — list of default URL categories
    - `app_protection.url_detected_action` — action when URL detected (`"block"` or `""`)
    - `app_protection.malicious_code_protection` — nested block with `name` and `action`
    - `data_protection.database_security` — list of CRUD operation rules (`name` + `action`)
- Fix `mask_data_in_storage` state consistency (now Optional+Computed, always set in state)
- Remove hardcoded credentials from example files
- Add `scripts/terraform-env.sh` helper for `.env`-based credential loading
- Update docs with new fields, `.env` workflow, and authentication guide

## v0.5.0 — Customer App Import-Only, SDK v0.3.1

- **Breaking:** `prisma-airs_customer_app` no longer supports `terraform apply` for new apps — use `terraform import` instead. The AIRS API has no POST endpoint for customer apps; they are created externally.
- Upgrade `prisma-airs-go` SDK to v0.3.1 (removes `Create`, fixes List endpoint, adds new fields)
- Add computed attributes: `agent_app`, `ai_sec_profile_name`
- `tsg_id` is now computed-only (set by the API, not the user)
- Update docs and sandbox examples to reflect import-only workflow

## v0.4.1 — SDK v0.3.0

- Upgrade `prisma-airs-go` SDK to v0.3.0 (docs/examples only, no API changes)

## v0.4.0 — SDK v0.2.1, ForceDelete, Schema Validators, Doc Overhaul

- Upgrade `prisma-airs-go` SDK to v0.2.1
- Use `ForceDelete` for security profile and custom topic deletion (removes JSON parse workaround)
- Add `ToxicContentAction` compound values for toxic-content model protection (`high:block, moderate:allow`, etc.)
- Add schema validation via `stringvalidator.OneOf` for all protection names and actions
- Add `terraform-plugin-framework-validators` dependency
- Comprehensive documentation audit: fix all resource/data source docs to match Go schemas
- Fix API key docs: add missing required fields (`auth_code`, `rotation_time_interval`, `rotation_time_unit`)
- Fix model security rules docs: remove non-existent filter arguments, correct attribute name (`rules` not `items`)
- Fix deployment profiles docs: add missing `auth_code` attribute
- Fix red team custom prompt set docs: add missing `properties`, `status`, `active`, `archive` attributes
- Fix security profile docs: add `alert_url_category` to app_protection reference
- Update all version references to `~> 0.4`

## v0.3.2 — Fix Profile ID Revision Handling

- Fix: handle API revision model that changes `profile_id` on update
- Profile reads now reconcile server-assigned IDs after update operations

## v0.3.1 — State Consistency Fixes

- Fix: state consistency bugs in security profile resource
- Ensure Terraform state stays in sync with API after create/update

## v0.3.0 — SDK v0.2.0, GetByID/GetByName Lookups

- Refactor: use SDK v0.2.0 `GetByID`/`GetByName` for profile lookups
- Upgrade `prisma-airs-go` SDK to v0.2.0

## v0.2.0 — Native HCL Security Profile Schema

- **Breaking:** replace `policy = jsonencode(...)` with native HCL blocks (`ai_security_profile`, `model_protection`, `agent_protection`, `data_protection`)
- Security profiles now use typed nested blocks instead of opaque JSON strings
- Enables Terraform plan diffs, validation, and auto-complete for all profile fields

## v0.1.0 — Initial Release

### Resources (7)

| Resource | Domain |
|----------|--------|
| `prisma-airs_security_profile` | Management |
| `prisma-airs_custom_topic` | Management |
| `prisma-airs_api_key` | Management |
| `prisma-airs_customer_app` | Management |
| `prisma-airs_model_security_group` | Model Security |
| `prisma-airs_red_team_target` | Red Team |
| `prisma-airs_red_team_custom_prompt_set` | Red Team |

### Data Sources (3)

| Data Source | Domain |
|-------------|--------|
| `prisma-airs_dlp_profiles` | Management |
| `prisma-airs_deployment_profiles` | Management |
| `prisma-airs_model_security_rules` | Model Security |

### Infrastructure

- Terraform Plugin Framework (not SDKv2)
- OAuth2 `client_credentials` authentication for all domains
- Environment variable fallback for all credentials
- GoReleaser with multi-platform builds and GPG signing
- GitHub Actions CI/CD (lint, test, docs deploy, release)
- MkDocs Material documentation site
- E2E test suite with cleanup utility
