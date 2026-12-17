# prisma-airs_iam_access_policy schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages an SCM IAM access policy (/iam/v1/access_policies) granting a role to a principal on a workspace scope PRN, tenant root PRN, or explicit PRN. Access policies are immutable; changing any input forces replacement.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `id` | `string` | computed | — | SCM IAM access policy identifier. |
| `principal` | `string` | required | — | Service account email or user principal receiving the role assignment. |
| `principal_display_name` | `string` | computed | — | Principal display name reported by SCM IAM when available. |
| `principal_type` | `string` | computed | — | Principal type reported by SCM IAM when available. |
| `resource` | `string` | optional, computed | — | Explicit SCM IAM resource PRN (for example prn:<tsg_id>::::<scope_name>). Computed automatically when scope_name or tenant_root is set; mutually exclusive with them in configuration. |
| `role` | `string` | required | — | SCM IAM role slug (for example superuser, view_only_admin, or a custom role slug). |
| `scope_name` | `string` | optional | — | SCM IAM scope name to target (expands to prn:<tsg_id>::::<scope_name>). Mutually exclusive with tenant_root and resource. |
| `tenant_root` | `bool` | optional | — | When true, targets the tenant root PRN (prn:<tsg_id>::::). Mutually exclusive with scope_name and resource. |
