# Provider architecture

Terraform owns desired configuration and state. Each implemented product module owns its SDK adapter, resource lifecycle, data sources, and registration metadata.

```mermaid
flowchart LR
  HCL[Native HCL] --> Provider[Provider composition]
  Provider --> Catalog[Product catalog]
  Catalog --> Platform[Platform & Workspaces]
  Catalog --> Runtime[AI Runtime Security]
  Catalog --> RedTeam[AI Red Teaming]
  Catalog --> Gateway[AI Gateway]
  Catalog --> SupplyChain[AI Supply Chain Security]
  Platform --> SDK[Prisma AIRS Go SDK v0.10.0]
  Runtime --> SDK
  RedTeam --> SDK
  Gateway --> SDK
  SupplyChain --> SDK
  Catalog --> Docs[Navigation and Registry docs]
  Provider --> State[Terraform state]
```

## Product ownership

`internal/products/platform`, `runtime`, `redteam`, `gateway`, and `supplychain` each expose a product definition. `internal/products/catalog.go` composes them. `platform` is registered with `TopLevel: true`, owning unprefixed parent types (`prisma-airs_workspace`, `prisma-airs_iam_access_policy`) while the four product domains own product-prefixed types. Constructors provide the public names; documentation metadata attaches each type to its guide and product.

`internal/provider` resolves shared OAuth defaults, parent endpoints (`workspace_service_endpoint`, `iam_endpoint`), and nested product endpoint blocks, then delegates client construction with `WithoutResponseDefaults: true` enabled across all SDK clients for drift-accurate decoding. Product-owned client slots flow through the framework's provider data; resources retrieve their own SDK type. Credential copies and cross-product SDK fields are not retained in the composition module.

The provider does not execute runtime prompt scans, model or artifact scan jobs, Red Team assessments, or Gateway inference requests. Network Broker channels remain externally managed.

## Lifecycle modules

- `platform/workspace.go`, `workspace_move.go`, `workspace_plan.go`, `workspace_import.go`: manage parent AIRS workspaces (`/airs/workspace/v1`) and canonical SCM IAM scope bindings (`airs_workspace`), implement `ResourceWithMoveState` from deprecated `prisma-airs_gateway_workspace`, checkpoint partial failures, and handle non-deletable (`HTTP 405`) remote workspaces safely.
- `platform/access_policy.go` & `access_policy_datasource.go`: manage standalone SCM IAM access policies (`prisma-airs_iam_access_policy`) across scope, tenant-root, and explicit PRN targets.
- `internal/tfutil/workspace.go`: centralizes workspace UUID/default validation, Create-only `ModifyPlan` enforcement (grandfathering existing unscoped state), adoption-safe `RequiresReplaceIf`, and `<workspace_id>/<id>` import parsing.
- `internal/tfutil/errors.go`: classifies typed SDK errors via `aisec.ClassifyOutcome` (`IsRejected`, `OutcomeUnknown`) and verifies remote absence after deletion (`FinishDelete`). Group tombstones and archived prompt sets are absent resources; a bare error message cannot establish deletion.
- `runtime/profile_history.go` & `profile_plan.go`: resolve workspace-scoped named revision histories, guard pagination, and keep unchanged policy leaves known while marking generated UUID/revision values unknown.
- `redteam/target_schema.go`, `target_config.go`, `target_state.go`: define native connection families, workspace-scoped client routing (`WithWorkspace` / `WithoutWorkspace`), redacted `*redteam.WorkspaceScopeError` diagnostics, and secret-preserving reconciliation.
- `gateway/resource.go`, `definitions.go`, `egress_allowlist.go`, `native.go`: reconcile stable identities, revision receipts, native values, workspace-scoped routing via `WithWorkspace`, clearable integration/MCP `tags`, optional custom immutable `slug`, and organization egress allowlists.
- `supplychain/`: cleanly delineates four resource families under `prisma-airs_supply_chain_*`:
  1. Unified Supply Chain Security Groups (`supply_chain_group`, `supply_chain_group_rule`, `data.supply_chain_groups`)
  2. Standalone Model Security (`supply_chain_model_security_group` with `MoveState` from deprecated `supply_chain_security_group`, plus filtered `data.supply_chain_security_rules`)
  3. GA Agent/Skill Artifact Security (`supply_chain_artifact_override`, `data.supply_chain_artifact_overrides`, `data.supply_chain_artifacts`, `data.supply_chain_artifact_scans`)
  4. Legacy AgentGuard preview (`supply_chain_skill_scanning_*`)

## Validation

Product-local tests cover conversion, revision plans, `MoveState`, workspace scoping, error redaction, and pagination. Composed-provider tests cover registration, v0.13.0 `UpgradeResourceState` compatibility, Protocol6 `MoveResourceState`, configuration routing, and real Terraform CLI lifecycle tests against local HTTP mocks. The catalog generator checks exact schema ownership, guide existence, and documentation freshness. Browser and pixel tests verify the shared Harness design.
