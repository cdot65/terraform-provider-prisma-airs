# AI Gateway workspace settings

`prisma-airs_gateway_workspace_settings` attaches AI Gateway-specific workspace configuration (`defaults`, `icon`, `rate_limits`, and `usage_limits`) to a parent AIRS workspace created by [`prisma-airs_workspace`](workspace.md), and exports the server-assigned AI Gateway `slug`. Available in provider v0.14.1+.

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

- **Parent workspace lifecycle stays in [`prisma-airs_workspace`](workspace.md):** Setting `icon` on AI Gateway does not mutate `prisma-airs_workspace.<name>.name`, so the two resources never conflict.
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

See the [exact workspace settings schema](../reference/generated/prisma-airs_gateway_workspace_settings.md) and [parent workspace guide](workspace.md).
