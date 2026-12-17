# v0.14.0 Live Verification and Lessons Learned

This record documents live end-to-end verification of `terraform-provider-prisma-airs` `v0.14.0` (built on published `prisma-airs-go v0.10.0`) against a live Prisma AIRS tenant. Every backup, import, `moved {}` state transition, and disposable CRUD cycle was executed against real PANW APIs using a locally built provider binary and sanitized credentials loaded in memory outside Terraform configuration.

## 1. Tenant Backup with `airs` CLI (`v9.5.0`)

Before running any Terraform operations, the live tenant was backed up privately using the native `airs` CLI (`v9.5.0`, preflight passing across Management OAuth, Workspace Service, SCM IAM, Runtime Security, Red Teaming, AI Gateway, and Supply Chain Security):

| Domain | Backup Artifact | Observed Tenant Inventory |
| --- | --- | --- |
| **Platform & Workspaces** | `workspaces.json`, `iam-scopes.json`, `iam-access-policies.json` | 5 active workspaces (including `Default Workspace`), 5 SCM IAM scopes, 20 IAM access policies |
| **AI Runtime Security** | `runtime-profiles-backup.json`, `runtime-topics.json`, `runtime-api-keys.json`, `runtime-customer-apps.json`, `runtime-deployment-profiles.json` | 4 security profiles (legacy, DLP-bound, and directional), 1 custom topic, 2 API keys, 2 customer apps, 1 deployment profile |
| **Enterprise DLP** | `dlp-backup.json` | 55 custom data patterns, 1 custom DLP profile, 0 custom dictionaries |
| **AI Gateway** | `gateway-*.json`, `gateway-by-workspace/*.json` | 9 egress allowlist domains, 4 integrations, 1 MCP integration, 4 deployments, workspace-scoped providers, guardrails, and routing configs |
| **AI Supply Chain Security** | `modelsec-*.json` | 5 Model Security groups, 1 default Supply Chain Security Group (5 `MODEL` + 1 `SKILL` child groups), 2 `SKILL` artifacts, 3 artifact scans, 0 artifact overrides |
| **AI Red Teaming** | `redteam/*.json` | 0 pre-existing targets, adapters, prompt sets, or broker channels |

## 2. Live `terraform import` and Zero-Drift Verification

Using the private backups, a read-only Terraform root declared 19 existing production resources across all five domains plus 12 live discovery data sources:

- **Platform & Workspaces:** 2 `prisma-airs_workspace` resources, 1 `prisma-airs_iam_access_policy`
- **AI Runtime Security:** 3 `prisma-airs_runtime_security_profile` resources (legacy, DLP-bound, and directional with granular prompt-injection categories), 1 `prisma-airs_runtime_custom_topic`, 1 `prisma-airs_runtime_api_key`, 1 `prisma-airs_runtime_customer_app`
- **AI Gateway:** 1 `prisma-airs_gateway_egress_allowlist`, 1 `prisma-airs_gateway_integration`, 1 `prisma-airs_gateway_mcp_integration`, 1 `prisma-airs_gateway_provider`, 1 `prisma-airs_gateway_config`, 1 `prisma-airs_gateway_guardrail`, 1 `prisma-airs_gateway_deployment`
- **AI Supply Chain Security:** 1 `prisma-airs_supply_chain_model_security_group`, 1 `prisma-airs_supply_chain_group`, 1 `prisma-airs_supply_chain_group_rule`

Results:
- **Imports:** `19/19` succeeded (`passed=19 failed=0`).
- **Convergence:** `terraform plan -detailed-exitcode` exited **0** (`No changes. Your infrastructure matches the configuration.`).
- **Granular policy preservation:** The imported directional production profile contained `mode: "custom"` and six `pi-category-list` prompt-injection categories not yet modeled in typed HCL; the provider's private policy snapshot preserved them transparently with zero drift.

## 3. Live Declarative `moved {}` State Transition Proofs

In an isolated scratch workspace, two real existing resources were imported under their deprecated v0.13.0 resource types, swapped to their v0.14.0 replacements with declarative `moved {}` blocks, and planned live:

1. `prisma-airs_gateway_workspace` → `prisma-airs_workspace`
2. `prisma-airs_supply_chain_security_group` → `prisma-airs_supply_chain_model_security_group`

Result: `terraform plan` reported **`Plan: 0 to add, 0 to change, 0 to destroy`** for both transitions with zero remote mutations.

## 4. Full Disposable CRUD Iteration Across All Five Domains

A disposable workspace and 20 clearly prefixed resources were created, verified, updated, re-planned for zero drift, and destroyed cleanly:

1. **Stage 1 (Platform & IAM):** Created `prisma-airs_workspace` (`scope_management = "managed"`) and `prisma-airs_iam_access_policy` granting the automation service account `superuser` on `prisma-airs_workspace.<name>.scope_name`. Verified via `airs-workspace-diagnose.sh` that all three planes (`workspaceService`, `gatewayData`, `gatewayAdmin`) reported `ACCESSIBLE` and the IAM scope was created and bound.
2. **Stage 2 (Create — 20/20 resources):** Created Gateway (`egress_allowlist`, tagged custom-slug `integration`, `integration_workspace_binding`, custom-slug `provider`, `guardrail`, `org_guardrail`, `config`, `usage_limit`, `rate_limit`, `service_api_key`), Runtime (`custom_topic`, directional `security_profile`), Red Team (`custom_prompt_set`, native REST `target`), and Supply Chain (`model_security_group`, unified `supply_chain_group`, `supply_chain_group_rule`, `artifact_override`). Follow-up `terraform plan -detailed-exitcode` exited **0**.
3. **Stage 3 (Update):** Exercised live in-place updates and immutable replacement across all five domains (workspace description, egress domain + clear description, integration tag removal, provider rename, directional profile latency rotation generating a new revision UUID, Red Team prompt-set description, Model Security group description, SCSG `PATCH` attaching `S3` child group, SCSG rule `BLOCKING -> DISABLED`, and artifact override replacement) → **`1 added, 9 changed, 1 destroyed`**, followed by zero-drift `terraform plan` (exit **0**).
4. **Stage 4 (Destroy):** `terraform destroy` cleanly tore down all 20 resources (`20 destroyed`), restoring the SCSG rule's `original_state`, deleting all Runtime profile revisions before the topic, unbinding and deleting the Terraform-owned IAM scope, and emitting the expected `HTTP 405` non-deletable workspace retention warning.

## 5. Key Findings and Operational Lessons

### Finding 1 — Product-Plane `x-workspace-id` Identifier Divergence (Fixed in PR #93 / #87)

Live testing revealed that Prisma AIRS product APIs do not accept the same `workspace_id` format:

| Product Plane | Expected `workspace_id` | Live Behavior When Mismatched |
| --- | --- | --- |
| **AI Gateway** (`prisma-airs_gateway_*`) | Workspace Service UUID (`prisma-airs_workspace.<name>.id`) | Requires strict UUID |
| **AI Red Teaming** (`prisma-airs_red_team_*`) | SCM IAM `scope_name` (`prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`) | Passing any Workspace UUID returns `HTTP 404 (resource_not_found)` |
| **AI Runtime Security** (`prisma-airs_runtime_*`) | SCM IAM `scope_name` (`prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`) | Passing a raw Workspace UUID writes outside the workspace's IAM scope |

In addition, immediately after creating a new `prisma-airs_workspace` with `scope_management = "managed"`, the calling service account must receive an explicit `prisma-airs_iam_access_policy` on `scope_name` with `depends_on` from workspace-scoped children so Terraform creates children after access is active and destroys them before revoking access.

**Resolution:** Updated `tfutil.RequireWorkspaceIDOnCreate`, all Runtime and Red Team `workspace_id` schema descriptions, and guides/examples in [PR #93](https://github.com/cdot65/terraform-provider-prisma-airs/pull/93) (closing [#87](https://github.com/cdot65/terraform-provider-prisma-airs/issues/87)).

### Finding 2 — Directional Profile Create Defaults and Validation (Fixed in PR #93 / #88)

Creating a directional `prisma-airs_runtime_security_profile` without `content_type_mode = "per_content_type"` or with omitted direction blocks (`tool_call`, `tool_response`) triggered an opaque `HTTP 400` from PANW's Runtime Profiles API.

**Resolution:** Added `ValidateConfig` validation requiring `content_type_mode` when `content_type_configurations` is configured, serialized omitted direction blocks as `{}` on Create (`ensureDirectionalBlocksForCreate`), and hydrated empty server-returned direction objects cleanly back to `nil` when omitted in HCL (`directionFromSDK`) in [PR #93](https://github.com/cdot65/terraform-provider-prisma-airs/pull/93) (closing [#88](https://github.com/cdot65/terraform-provider-prisma-airs/issues/88)). Live re-verification created a directional profile with only `prompt` and `response` blocks, passed `terraform plan -detailed-exitcode` (exit **0**), and destroyed cleanly.

### Finding 3 — HCL-Native SCSG Rule Instance Discovery (Implemented in PR #93 / #89)

Configuring `prisma-airs_supply_chain_group_rule` previously required looking up `rule_instance_uuid` out-of-band via `airs model-security scsg rule-instances list`.

**Resolution:** Added `data.prisma-airs_supply_chain_group_rule_instances` backed by `SupplyChainGroups.ListAllRuleInstances` in [PR #93](https://github.com/cdot65/terraform-provider-prisma-airs/pull/93) (closing [#89](https://github.com/cdot65/terraform-provider-prisma-airs/issues/89)). Live verification queried the tenant's `Default` SCSG with `artifact_type = "SKILL"` and returned all 14 rule instances directly in Terraform outputs.

### Finding 4 — Upstream Wrapper SCSG Retention on Legacy `/v1/security-groups` Delete (Documented in PR #93 / #90)

Creating a standalone `prisma-airs_supply_chain_model_security_group` (`/v1/security-groups`) causes the PANW backend to auto-create a companion wrapper Supply Chain Security Group containing both the `MODEL` child and an auto-attached 14-rule `SKILL` child. Destroying the legacy group deletes only the `MODEL` child, leaving the wrapper SCSG active until explicitly removed. By contrast, `prisma-airs_supply_chain_group` (`/v1/supply-chain-security-groups`) creates and deletes with zero orphans.

**Resolution:** Documented on `supply-chain-model-security-group` and `model-security-group` in [PR #93](https://github.com/cdot65/terraform-provider-prisma-airs/pull/93) (closing [#90](https://github.com/cdot65/terraform-provider-prisma-airs/issues/90)).

## 6. Tracked Follow-Up Issues

Issues filed from this live verification campaign for future SDK and provider milestones:

| Repository | Issue | Summary |
| --- | --- | --- |
| `terraform-provider-prisma-airs` | [#91](https://github.com/cdot65/terraform-provider-prisma-airs/issues/91) | Add Enterprise DLP management resources (`dlp_data_pattern`, `dlp_profile`, `dlp_dictionary`) backed by `aisec/dlp` |
| `terraform-provider-prisma-airs` | [#92](https://github.com/cdot65/terraform-provider-prisma-airs/issues/92) | Support granular Prompt Injection category policies (`mode = "custom"`, `pi_category_list`) on `prisma-airs_runtime_security_profile` |
| `prisma-airs-go` | [#133](https://github.com/cdot65/prisma-airs-go/issues/133) | Handle non-object or malformed `application/json` 400 error bodies in `ExtractErrorMessageWithContentType` |
| `prisma-airs-go` | [#134](https://github.com/cdot65/prisma-airs-go/issues/134) | Model `mode` and `pi-category-list` on `aisec/runtime.ModelProtectionConfig` |

## 7. Validated Repository Examples

All 11 folders under `examples/` (including `examples/complete/` configuring all 32 active resources and focused roots for `platform/`, `gateway/`, `runtime/`, `red-team/`, `agent-security/`, and `model-security/`) pass `terraform fmt -check -recursive examples/` and offline `terraform validate` against the built v0.14.0 provider binary. Private backup files, credential bridges, and scratch state remain outside version control.
