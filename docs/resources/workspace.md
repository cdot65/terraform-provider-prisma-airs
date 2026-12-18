---
page_title: "prisma-airs_workspace (Resource)"
subcategory: "Platform & Workspaces"
---

# prisma-airs_workspace Resource

`prisma-airs_workspace` manages a parent-level Prisma AIRS workspace in the AIRS Workspace Service (`/airs/workspace/v1`) and coordinates dedicated or externally managed SCM IAM scope binding (`resource_type = "airs_workspace"`). Available in provider v0.14.0 using published Go SDK v0.10.0.

## Example

```hcl
# Workspace: Create a parent workspace with a dedicated managed SCM IAM scope.
resource "prisma-airs_workspace" "applications" {
  name             = "Application workspace"
  description      = "Shared workspace for Gateway, Runtime Security, and Red Team."
  scope_name       = "tf_airs_apps_prod"
  scope_management = "managed"
}

resource "prisma-airs_gateway_config" "applications" {
  name         = "Application routing"
  workspace_id = prisma-airs_workspace.applications.id
  config = {
    provider = "openai"
    retry = {
      attempts = 1
    }
  }
}
```

## Workspace identifier by product plane

Each Prisma AIRS product plane expects a specific workspace identifier in `workspace_id`:

| Product plane | Expected `workspace_id` value | Example |
| --- | --- | --- |
| **AI Gateway** (`prisma-airs_gateway_*`) | Workspace Service UUID | `prisma-airs_workspace.applications.id` |
| **AI Runtime Security** (`prisma-airs_runtime_*`) | SCM IAM scope name | `prisma-airs_workspace.applications.scope_name` or `"workspace_default"` |
| **AI Red Teaming** (`prisma-airs_red_team_*`) | SCM IAM scope name | `prisma-airs_workspace.applications.scope_name` or `"workspace_default"` |

**Do not pass Workspace UUIDs to Runtime or Red Team resources**
Passing `prisma-airs_workspace.<name>.id` (the Workspace UUID) to AI Red Teaming resources returns `HTTP 404 (resource_not_found)`, and passing it to AI Runtime Security writes outside the workspace's IAM scope. Always pass `prisma-airs_workspace.<name>.scope_name` (or `"workspace_default"`) to Runtime and Red Team resources, and pass `prisma-airs_workspace.<name>.id` to AI Gateway resources.

When creating a brand-new workspace with `scope_management = "managed"`, grant the calling service account an explicit [`prisma-airs_iam_access_policy`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/iam-access-policy/) on `prisma-airs_workspace.<name>.scope_name` and add `depends_on` on workspace-scoped child resources so Terraform creates children after IAM access is active and destroys them before revoking the policy.

## Scope ownership and destruction

| Mode | Creation | Destruction |
| --- | --- | --- |
| `managed` | Create a new dedicated SCM IAM scope, create the workspace, bind `airs_workspace` to the workspace UUID | Verify dedicated ownership, unbind and delete the owned IAM scope, confirm absence, remove Terraform state, emit a retention warning |
| `external` | Read the specified existing SCM IAM scope and create the workspace | Make no IAM writes, remove Terraform state, emit a retention warning |

**Non-deletable remote workspaces**
The AIRS Workspace Service does not support workspace deletion (`DELETE /airs/workspace/v1/workspaces/{id}` returns `HTTP 405 Method Not Allowed`). Running `terraform destroy` cleans up any Terraform-owned dedicated IAM scope, removes the resource from Terraform state, and emits a warning recording the retained remote workspace UUID.

External owners maintain their own IAM bindings and role assignments. Managed scopes must remain dedicated to this workspace: any unrelated resource binding blocks scope updates and destruction. `scope_name` and `scope_management` changes require replacement. `name` and `description` update in place via `PUT`; removing a configured `description` clears it remotely by sending `description: null`.

## Migrating from `prisma-airs_gateway_workspace`

Use a declarative Terraform `moved` block (Terraform 1.8+) to migrate an existing `prisma-airs_gateway_workspace` into `prisma-airs_workspace` without replacing the workspace or recreating its IAM scope:

```hcl
# Migration: Move an existing Gateway workspace into the parent workspace resource.
moved {
  from = prisma-airs_gateway_workspace.applications
  to   = prisma-airs_workspace.applications
}

resource "prisma-airs_workspace" "applications" {
  name             = "Application workspace"
  scope_name       = "tf_gateway_apps_prod"
  scope_management = "managed"
}
```

If the moved `prisma-airs_gateway_workspace` state contained Gateway-only settings (`icon`, `defaults`, `rate_limits`, or `usage_limits`), Terraform emits a warning noting those settings are not managed by `prisma-airs_workspace` and leaves their existing remote values untouched. Pair `prisma-airs_workspace` with [`prisma-airs_gateway_workspace_settings`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/gateway-workspace-settings/) (and run `terraform import prisma-airs_gateway_workspace_settings.<name> '<workspace-uuid>'`) to continue managing Gateway-only defaults, icon, and workspace limits.

## Import and recovery

```bash
terraform import prisma-airs_workspace.applications '<workspace-uuid>'
terraform import prisma-airs_workspace.applications '<workspace-uuid>/<scope-name>'
```

Ordinary import defaults to `scope_management = "external"`. Explicit dedicated-scope adoption requires an existing SCM IAM scope bound solely to this workspace UUID via `airs_workspace`:

```bash
terraform import prisma-airs_workspace.applications 'managed/<workspace-uuid>/<scope-name>'
```

Provisioning saves checkpoints (`provisioning_stage` and `scope_ownership_token`) before follow-up writes so uncertain `POST` failures are reconciled rather than blindly replayed. After a partial create failure, inspect `provisioning_stage`, run `terraform untaint <address>` if you intend to resume, and apply the recovery plan.

## Complete schema

See the [exact workspace schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_workspace/), [workspace lookup](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/workspace/), and [workspace list](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/workspaces/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp reported by the AIRS Workspace Service. |
| `created_by` | `string` | computed | — | Creator identifier reported by the AIRS Workspace Service. |
| `description` | `string` | optional | — | Optional workspace description. Removing a previously configured value clears it remotely via PUT with null. |
| `id` | `string` | computed | — | Workspace UUID used across Gateway, Runtime Security, and Red Team. A pending recovery identity may be retained after an uncertain create. |
| `is_default` | `bool` | computed | — | Whether this is the tenant default workspace. |
| `name` | `string` | required | — | Workspace display name. Mutable in place via PUT without changing the workspace UUID or scope. |
| `provisioning_stage` | `string` | computed | — | Last completed provisioning stage; retained after partial failures so recovery does not replay uncertain POSTs. |
| `scope_binding_ready` | `bool` | computed | — | Whether the SCM IAM scope contains the canonical airs_workspace binding for this workspace UUID. Does not grant access-policy permissions. |
| `scope_management` | `string` | required | — | managed creates, binds, and cleans a dedicated SCM IAM scope; external reads an existing scope and never writes IAM. |
| `scope_name` | `string` | required | — | Stable SCM IAM scope name (never its composite display ID). |
| `scope_owned` | `bool` | computed | — | Whether Terraform acknowledged dedicated ownership of the SCM IAM scope. |
| `scope_ownership_token` | `string` | computed | — | Random correlation token saved before managed IAM scope creation; never a credential or permission grant. |
| `status` | `string` | computed | — | Remote workspace lifecycle status. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID owning this workspace. |
| `updated_at` | `string` | computed | — | Last update timestamp reported by the AIRS Workspace Service, or null when never updated. |
