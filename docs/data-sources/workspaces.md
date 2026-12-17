---
page_title: "prisma-airs_workspaces (Data Source)"
subcategory: "Platform & Workspaces"
---

# prisma-airs_workspaces Data Source

`prisma-airs_workspaces` lists workspaces from the parent AIRS Workspace Service (`/airs/workspace/v1`) with optional pagination and name filters.

```hcl
# Discovery: List workspaces matching a name substring.
data "prisma-airs_workspaces" "applications" {
  name  = "Application"
  limit = 50
}
```

Supports optional `limit` (1–100), `offset`, `name` (substring), and `exact_name` filters. Results expose `items` and `total_count`.

See the [exact list schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_workspaces/) and [workspace lookup](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/workspace/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `exact_name` | `string` | optional | — | Optional exact workspace name filter. |
| `items` | `list(object)` | computed | — | Safe metadata for the returned workspaces. |
| `limit` | `number` | optional | — | Maximum number of workspaces to return (1-100; omitted uses service default). |
| `name` | `string` | optional | — | Optional case-insensitive substring filter on workspace name. |
| `offset` | `number` | optional | — | Zero-based pagination offset. |
| `total_count` | `number` | computed | — | Total number of matching workspaces reported by the AIRS Workspace Service. |

#### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `created_by` | `string` | computed | — | Creator identifier. |
| `description` | `string` | computed | — | Workspace description, or null when unset. |
| `id` | `string` | computed | — | Workspace UUID. |
| `is_default` | `bool` | computed | — | Whether this is the tenant default workspace. |
| `name` | `string` | computed | — | Workspace display name. |
| `scope_name` | `string` | computed | — | SCM IAM scope name. |
| `status` | `string` | computed | — | Remote workspace status. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp, or null when never updated. |
