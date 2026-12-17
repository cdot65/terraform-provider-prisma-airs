# prisma-airs_workspace schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages a top-level Prisma AIRS workspace in the AIRS Workspace Service (/airs/workspace/v1) with dedicated or externally managed SCM IAM scope binding. Workspace Service records are non-deletable (HTTP 405); destroying this resource cleans up owned managed IAM scopes and removes Terraform state.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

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
