---
page_title: "prisma-airs_workspace (Data Source)"
subcategory: "Platform & Workspaces"
---

# prisma-airs_workspace Data Source

`prisma-airs_workspace` reads safe metadata for a single workspace from the parent AIRS Workspace Service (`/airs/workspace/v1`) by `id` or `exact_name`.

```hcl
# Discovery: Read a workspace by UUID or exact display name.
data "prisma-airs_workspace" "by_id" {
  id = var.workspace_id
}

data "prisma-airs_workspace" "by_name" {
  exact_name = "Application workspace"
}
```

Specify exactly one of `id` or `exact_name`. Returns the workspace UUID, display name, description, IAM scope name, default-workspace indicator, status, tenant ID, timestamps, and creator. Lookups never create, bind, or modify IAM scopes.

See the [exact lookup schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/data-source-prisma-airs_workspace/) and [managed workspace guide](https://cdot65.github.io/terraform-provider-prisma-airs/resources/workspace/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `created_by` | `string` | computed | — | Creator identifier. |
| `description` | `string` | computed | — | Workspace description, or null when unset. |
| `exact_name` | `string` | optional | — | Exact workspace display name to look up. Exactly one of id or exact_name must be set. |
| `id` | `string` | optional, computed | — | Workspace UUID to read. Exactly one of id or exact_name must be set. |
| `is_default` | `bool` | computed | — | Whether this is the tenant default workspace. |
| `name` | `string` | computed | — | Workspace display name. |
| `scope_name` | `string` | computed | — | SCM IAM scope name bound to the workspace. |
| `status` | `string` | computed | — | Remote workspace status. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp, or null when never updated. |
