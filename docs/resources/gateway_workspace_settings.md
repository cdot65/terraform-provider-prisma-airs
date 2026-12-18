---
page_title: "prisma-airs_gateway_workspace_settings (Resource)"
subcategory: "AI Gateway"
---

# prisma-airs_gateway_workspace_settings Resource

`prisma-airs_gateway_workspace_settings` attaches AI Gateway-specific workspace configuration (`defaults`, `icon`, `rate_limits`, and `usage_limits`) to a parent AIRS workspace created by [`prisma-airs_workspace`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/workspace/), and exports the server-assigned AI Gateway `slug`. Available in provider v0.14.1+.

## Example

```hcl
# Workspace: Create a parent AIRS workspace and attach AI Gateway defaults and limits.
variable "workspace_metadata" {
  description = "Tenant-approved workspace metadata passed to Gateway requests."
  type        = map(string)
}

resource "prisma-airs_workspace" "applications" {
  name             = "Application workspace"
  description      = "Shared workspace for Gateway, Runtime Security, and Red Team."
  scope_name       = "tf_airs_apps_prod"
  scope_management = "managed"
}

resource "prisma-airs_gateway_workspace_settings" "applications" {
  workspace_id = prisma-airs_workspace.applications.id
  icon         = "rocket"

  defaults = {
    metadata = var.workspace_metadata
  }

  rate_limits = [
    {
      type  = "requests"
      unit  = "rpm"
      value = 60
    }
  ]

  usage_limits = [
    {
      type         = "tokens"
      credit_limit = 100000
    }
  ]
}
```

## Ownership and destroy behavior

`prisma-airs_gateway_workspace_settings` never creates, renames, or archives the workspace and never writes SCM IAM scopes:

- **Parent workspace lifecycle stays in [`prisma-airs_workspace`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/workspace/):** Setting `icon` on AI Gateway does not mutate `prisma-airs_workspace.<name>.name`, so the two resources never conflict.
- **Explicit attribute ownership:** Configured `defaults`, `icon`, `rate_limits`, and `usage_limits` are owned as complete values. Removing a previously managed attribute clears that setting remotely; unconfigured attributes remain unmanaged.
- **Safe destroy:** Destroying `prisma-airs_gateway_workspace_settings` clears only the settings it managed (`defaults`, `icon`, `rate_limits`, `usage_limits`) and leaves the parent AIRS workspace active and untouched.
- **Default routing config (`defaults.config_id`):** Reference a `prisma-airs_gateway_config` in this workspace without creating a dependency cycle because `prisma-airs_gateway_config` depends on `prisma-airs_workspace.<name>.id`, not on `prisma-airs_gateway_workspace_settings`.
- **Credential safety:** Embedded credentials inside `defaults.metadata` are rejected at validation, write, and import time. Use credential references or separate integrations instead.
- **Usage-policy cardinality:** AI Gateway permits one workspace-level usage policy. Do not also attach a standalone `prisma-airs_gateway_usage_limit` targeting the same workspace if you manage `usage_limits` here.

## Migrating from `prisma-airs_gateway_workspace`

After moving your workspace state to `prisma-airs_workspace` with a `moved {}` block, adopt any existing Gateway-only settings into `prisma-airs_gateway_workspace_settings` with `terraform import`:

```bash
terraform import prisma-airs_gateway_workspace_settings.applications '<workspace-uuid>'
```

Import hydrates active remote `icon`, `defaults`, `rate_limits`, and `usage_limits` values while leaving unset or empty settings null, and rejects remote `defaults.metadata` documents that contain embedded credentials.

## Complete schema

See the [exact workspace settings schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_gateway_workspace_settings/) and [parent workspace guide](https://cdot65.github.io/terraform-provider-prisma-airs/resources/workspace/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `defaults` | `single(object)` | optional | — | Owns the complete default config selection and metadata object. Removing a previously configured object clears those fields. Unreadable allow_config_override is not supported. |
| `icon` | `string` | optional | — | Gateway workspace icon. Removing a previously configured value clears it without altering the parent workspace name. |
| `id` | `string` | computed | — | AIRS workspace UUID matching workspace_id. |
| `last_updated_at` | `string` | computed | — | Last update timestamp reported by AI Gateway. |
| `rate_limits` | `list(object)` | optional | — | Owns the complete workspace rate-policy collection. Empty or removed collections clear the previously managed policies. |
| `slug` | `string` | computed | — | Server-assigned AI Gateway workspace slug. |
| `status` | `string` | computed | — | Remote AI Gateway workspace lifecycle status. |
| `usage_limits` | `list(object)` | optional | — | Owns the complete workspace usage-policy collection (the service permits one policy). Empty or removed collections clear its associations; hidden backing-record deletion is not asserted. |
| `workspace_id` | `string` | required | — | AIRS workspace UUID (for example prisma-airs_workspace.<name>.id) whose Gateway-specific settings are managed. |

#### Attributes.defaults

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `config_id` | `string` | optional | — | Existing default config UUID. Use references rather than embedded credentials. |
| `metadata` | `dynamic` | optional | — | Native HCL metadata object. Embedded credential fields are rejected. |

#### Attributes.rate_limits

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `type` | `string` | required | — | Measurement type, for example requests. |
| `unit` | `string` | required | — | Rate unit, for example rpm. |
| `value` | `number` | required | — | Nonnegative integer rate. |

#### Attributes.usage_limits

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `alert_threshold` | `number` | optional | — | Optional nonnegative alert threshold; zero is explicit. |
| `credit_limit` | `number` | required | — | Nonnegative usage allowance. |
| `next_usage_reset_at` | `string` | optional | — | Optional next reset timestamp in RFC 3339 format. |
| `periodic_reset` | `string` | optional | — | Optional reset cadence, such as monthly or weekly. |
| `periodic_reset_days` | `number` | optional | — | Optional positive custom reset interval in days. |
| `type` | `string` | required | — | Usage measurement type, for example tokens. |
