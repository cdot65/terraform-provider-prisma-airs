---
page_title: "Migrate to the updated provider"
---

# Migrate to the updated provider

## Upgrading from v0.13.0 to v0.14.0

Provider v0.14.0 adopts published Go SDK v0.10.0 and promotes workspaces and SCM IAM access policies to the top-level **Platform & Workspaces** domain while adding unified Supply Chain Security Groups and GA Agent/Skill Artifact resources. **Existing v0.13.0 Terraform state and HCL configurations continue to work with zero breaking changes.**

Back up state in protected storage before upgrading (`terraform state pull > protected-backup.tfstate`).

### What changes at a glance

| Area | Existing v0.13.0 state | New v0.14.0 configurations | Migration path |
| --- | --- | --- | --- |
| Workspaces | `prisma-airs_gateway_workspace` continues working (deprecated) | Use `prisma-airs_workspace` (+ `prisma-airs_gateway_workspace_settings` for Gateway `defaults`, `icon`, and workspace limits) | Declarative `moved {}` block (Terraform 1.8+) + optional `terraform import` of settings |
| IAM endpoint | `gateway.iam_endpoint` continues working (deprecated) | Use top-level `iam_endpoint` | Move attribute out of `gateway {}` block |
| Runtime & Red Team `workspace_id` | Grandfathered when omitted; no forced replacement | Required on all newly created resources | Adopt `workspace_id` in place without replacement |
| Model Security groups | `prisma-airs_supply_chain_security_group` continues working (deprecated) | Use `prisma-airs_supply_chain_model_security_group` or unified `prisma-airs_supply_chain_group` | Declarative `moved {}` block (zero diff) |

### 1. Move Gateway workspaces to parent `prisma-airs_workspace`

Workspaces are now a first-class parent resource shared across AI Gateway, AI Runtime Security, and AI Red Teaming. Replace `prisma-airs_gateway_workspace` with `prisma-airs_workspace` and add a declarative `moved` block so Terraform transfers state in place without recreating the workspace or its IAM scope:

```hcl
# Migration: Transfer Gateway workspace state to the parent workspace resource.
moved {
  from = prisma-airs_gateway_workspace.applications
  to   = prisma-airs_workspace.applications
}

resource "prisma-airs_workspace" "applications" {
  name             = "Application workspace"
  description      = "Shared workspace for Gateway, Runtime Security, and Red Team"
  scope_name       = "tf_gateway_apps_prod"
  scope_management = "managed"
}

resource "prisma-airs_iam_access_policy" "applications_admin" {
  principal  = "airs-automation@example.com"
  role       = "prisma_airs_workspace_admin"
  scope_name = prisma-airs_workspace.applications.scope_name
}
```

**Gateway-only workspace settings and destroy behavior**
If the moved `prisma-airs_gateway_workspace` state had Gateway-only settings (`icon`, `defaults`, `rate_limits`, or `usage_limits`), Terraform emits a warning during state move noting those settings are not managed by `prisma-airs_workspace` and leaves their existing remote values untouched. Add a [`prisma-airs_gateway_workspace_settings`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/gateway-workspace-settings/) resource bound to `workspace_id = prisma-airs_workspace.<name>.id` and adopt the existing remote values via `terraform import prisma-airs_gateway_workspace_settings.<name> '<workspace-uuid>'`. Because the AIRS Workspace Service does not support workspace deletion (`HTTP 405`), destroying `prisma-airs_workspace` cleans up any Terraform-owned dedicated IAM scope, removes Terraform state, and logs a warning with the retained remote workspace UUID.

### 2. Move Model Security groups to `prisma-airs_supply_chain_model_security_group`

To clearly distinguish standalone Model Security groups from unified Supply Chain Security Groups (`prisma-airs_supply_chain_group`), migrate `prisma-airs_supply_chain_security_group` to `prisma-airs_supply_chain_model_security_group` with a one-line `moved` block. State transfers losslessly with zero diff and zero remote calls:

```hcl
# Migration: Delineate standalone Model Security groups in place with zero diff.
moved {
  from = prisma-airs_supply_chain_security_group.ml_models
  to   = prisma-airs_supply_chain_model_security_group.ml_models
}

resource "prisma-airs_supply_chain_model_security_group" "ml_models" {
  name        = "production-ml-models"
  description = "Security group for production ML models"
  source_type = "HUGGING_FACE"
}
```

Remove the `moved {}` block in a later commit after all environments have applied the state transition.

### 3. Adopt `workspace_id` on Runtime and Red Team resources

All new Runtime (`prisma-airs_runtime_security_profile`, `prisma-airs_runtime_custom_topic`, `prisma-airs_runtime_api_key`) and Red Team (`prisma-airs_red_team_target`, `prisma-airs_red_team_adapter`, `prisma-airs_red_team_custom_prompt_set`) resources must specify `workspace_id` at plan time using the workspace's **SCM IAM `scope_name`** (`prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`). By contrast, AI Gateway resources (`prisma-airs_gateway_*`) continue to take the **Workspace Service UUID** (`prisma-airs_workspace.<name>.id`).

- **Existing state is grandfathered:** Unscoped resources already in v0.13.0 state continue to refresh and update in place without replacement.
- **In-place adoption:** Setting `workspace_id = "workspace_default"` on an existing unscoped Runtime resource, or setting `workspace_id = "<scope-name>"` (for example `prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`) on an existing unscoped Red Team resource, adopts the workspace in place without replacement.
- **Switching explicit workspaces:** Changing `workspace_id` from one explicit workspace to another plans replacement (as the remote services do not move resources across workspaces).
- **Scoped imports:** Pass `<scope_name>/<resource_id>` to `terraform import` to import directly into a specific workspace. Bare IDs remain supported (defaulting Runtime imports to `workspace_default` and leaving Red Team imports unscoped).

### 4. Promote `iam_endpoint` to the provider root

Move any `gateway.iam_endpoint` override to the top-level `iam_endpoint` attribute (and optionally configure `workspace_service_endpoint` for custom environments):

```hcl
# Provider: Configure shared parent endpoints at the top level.
provider "prisma-airs" {
  workspace_service_endpoint = "https://api.sase.paloaltonetworks.com/airs/workspace/v1"
  iam_endpoint               = "https://api.apps.paloaltonetworks.com/iam/v1"
}
```

Configuring both `iam_endpoint` and `gateway.iam_endpoint` with different values returns a configuration error.

---

## Migrate v0.7.0 to v0.8.0 names and settings

Provider v0.8.0 grouped existing functionality by product and used Go SDK v0.8.1. The provider address remains `cdot65/prisma-airs`. When upgrading from v0.7.0 or earlier, upgrade HCL and state together before applying; the provider does not register aliases for pre-v0.8.0 type names.

| Old type | New type |
| --- | --- |
| `prisma-airs_security_profile` | `prisma-airs_runtime_security_profile` |
| `prisma-airs_custom_topic` | `prisma-airs_runtime_custom_topic` |
| `prisma-airs_api_key` | `prisma-airs_runtime_api_key` |
| `prisma-airs_customer_app` | `prisma-airs_runtime_customer_app` |
| `prisma-airs_model_security_group` | `prisma-airs_supply_chain_model_security_group` (or deprecated `prisma-airs_supply_chain_security_group`) |
| `prisma-airs_dlp_profiles` | `prisma-airs_runtime_dlp_profiles` |
| `prisma-airs_deployment_profiles` | `prisma-airs_runtime_deployment_profiles` |
| `prisma-airs_model_security_rules` | `prisma-airs_supply_chain_security_rules` |

Red Teaming type names remain unchanged. Update references and outputs as well as declarations. Move `mgmt_endpoint` into `runtime`; move `red_team_data_endpoint` / `red_team_mgmt_endpoint` into `red_team` as `data_endpoint` / `mgmt_endpoint`; move `model_sec_data_endpoint` / `model_sec_mgmt_endpoint` into `supply_chain` with the same nested attribute names. Endpoint environment variables remain unchanged; shared OAuth attributes stay at the top level.

Pause concurrent Terraform runs and back up state in protected storage. With v0.7.0 still installed, record each resource's import identifier and configured secrets before changing HCL. Follow the individual [lifecycle guides](https://cdot65.github.io/terraform-provider-prisma-airs/reference/) for supported IDs; security profiles import by `profile_name`, customer apps by `app_name`, and keys/topics/groups by their documented identifiers. Record the profile name, not its current UUID. Red Teaming types are unchanged and need no state removal or re-import for this product refactor.

Before switching provider versions, use the installed v0.7.0 provider to remove **all** renamed managed resource and data-source addresses from state in one step. Use `terraform state list` to inventory the full addresses, including module prefixes and `for_each`/`count` indices. Shell-quote indexed addresses, for example `'module.m.prisma-airs_custom_topic.t["a"]'`. Keep Red Teaming addresses in state. Do not plan, apply, or import while any renamed old-type address remains: the new provider has no schema for it.

After updating HCL and selecting `~> 0.14.0`, run `terraform init -upgrade` and import each recorded remote object into its new address. For a profile, topic, and DLP catalog, the sequence is:

```bash
terraform state pull > protected-backup.tfstate
# With v0.7.0 still installed; include EVERY renamed address from your inventory.
terraform state rm 'prisma-airs_security_profile.first' 'prisma-airs_custom_topic.topic' 'data.prisma-airs_dlp_profiles.catalog'
# Update declarations/references and select ~> 0.14.0, then initialize.
terraform init -upgrade
terraform import 'prisma-airs_runtime_security_profile.first' '<recorded-profile-name>'
terraform import 'prisma-airs_runtime_custom_topic.topic' '<recorded-topic-id>'
# Imports and the final plan re-read the renamed data sources.
terraform plan
```

`state rm` forgets ownership without deleting the remote object. Do not apply between removal and completion of all imports. Leaving other old-type entries in state can make import/plan fail while decoding unsupported schemas. Cross-type `moved` blocks are supported specifically for `prisma-airs_gateway_workspace` → `prisma-airs_workspace` and `prisma-airs_supply_chain_security_group` → `prisma-airs_supply_chain_model_security_group`, not for pre-v0.8.0 type names. Re-import cannot recover the one-time API-key secret. The `api_key` output is computed-only, so it cannot be restored by setting a configuration argument. After removal/import, references to that attribute will plan to null, including outputs or secret-store resources. Preserve an existing key value in your protected external secret store before migration and update downstream consumers to use it, rather than the imported resource's null secret. If the value is unavailable, deliberate key replacement/rotation is needed to obtain a new secret; assess application impact first. Configured key creation inputs remain in HCL. Red Teaming state and its configured credentials need no re-import for this refactor. Importing profiles adopts all revisions under the resolved name; no rename is needed for this migration. Rename data-source declarations and remove their old state entries with the managed resources; they are read again during import/planning.

If a migration fails, stop without applying and recover using your backend's protected state version. Inspect the final plan: renamed resources should remain imported objects, not replacements. Review any actual remote drift separately.

## Upgrading v0.6.3 or earlier

The v0.7.0 native HCL and lifecycle changes below also apply when coming from an older release.

## Review existing ownership

Back up state in your protected backend and inventory the resources already managed at each Terraform address. Plan in a disposable environment before applying to a shared tenant. Existing HCL and state may require refactoring or explicit re-import.

| Area | Required action |
| --- | --- |
| Red Team target | Replace `connection_params` JSON input with exactly one native connection block and, where needed, an authentication block |
| Prompt set | Remove the unsupported `properties` input |
| Security profile | Treat the name as the managed history; changes generate UUIDs and revisions |
| DLP profile reference | Supply nonempty `log_severity` for every `dlp_data_profile` block |
| Deployment profiles | Treat `profile_id`, `auth_code`, and `details` as sensitive values |
| Customer app | Import existing apps; rename and create are unsupported |

## Write target inputs as native HCL

```hcl
# Inputs: Supply environment-specific values; load sensitive values from your secret store.
variable "app_token" {
  type      = string
  sensitive = true
}

variable "workspace_id" {
  type = string
}

# Target: Register the endpoint contract; apply does not run an assessment.
resource "prisma-airs_red_team_target" "app" {
  name         = "production-app"
  workspace_id = var.workspace_id

  rest {
    api_endpoint = "https://app.example.com/chat"

    request_headers = {
      "Content-Type" = "application/json"
    }

    request_body = {
      prompt      = "{INPUT}"
      stream      = false
      temperature = 0
    }

    response_body = {
      answer = "{RESPONSE}"
    }

    response_key = "answer"
  }

  headers_auth {
    headers = {
      Authorization = "Bearer ${var.app_token}"
    }
  }
}
```

Preserve the Terraform address where appropriate. Native blocks preserve false, zero, null, empty values, and nested objects/lists. For an existing CUSTOM/REST target, `rest/<uuid>` (or `<workspace_id>/rest/<uuid>`) is the [import hint](https://cdot65.github.io/terraform-provider-prisma-airs/resources/red-team-target/#import-and-outputs); plain UUID import selects `custom`. Imported credentials and payloads that the API cannot recover remain null until configured.

## Understand replacement and update plans

Any setting change inside `openai`, `hugging_face`, `databricks`, or `bedrock` plans replacement. Custom transport mode/authentication method changes update in place; removing configured authentication or connection fields plans replacement. Clearing a Network Broker channel also plans target replacement. The channel remains externally managed.

Security profile policy edits update the Terraform resource while AIRS creates a new revision UUID. A rename creates version 1 under the new name and leaves the old history. Destroy owns all revisions of the currently managed name.

All API-key create inputs plan replacement. Imported keys have no recoverable key secret. Key deletion can also delete its associated customer app. Clearing a prompt-set description plans replacement and archives the old set.

## Verify the new state

```bash
terraform validate
terraform plan -out=migration.tfplan
terraform apply migration.tfplan
terraform plan -detailed-exitcode
```

Inspect every replacement and profile-name change before apply. A stable follow-up plan should exit 0. Protect the saved plan and state, including sensitive deployment-profile aliases. If outputting deployment details or API-key values, declare `sensitive = true`.

## v0.10.0 workspaces and Skill Scanning

Existing product-prefixed addresses remain registered. Skill Scanning adds tenant configuration, individual rule state, trusted overrides and read-only scan discovery; authorization-code inputs require Terraform 1.11+.

Workspace ownership is explicit. Creating a managed scope with an existing name is refused. Import an existing workspace in external mode by default, or explicitly adopt a dedicated, already-bound scope using the managed import prefix. Imported optional settings remain unmanaged until configured. Review [parent workspace lifecycle](https://cdot65.github.io/terraform-provider-prisma-airs/resources/workspace/) and [legacy Gateway workspace recovery](https://cdot65.github.io/terraform-provider-prisma-airs/resources/gateway-workspace/) before adopting objects or changing scope mode/name.
