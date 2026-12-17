# prisma-airs_workspace schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Reads safe metadata for a single Prisma AIRS workspace from the AIRS Workspace Service (/airs/workspace/v1) by UUID or exact_name.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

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
