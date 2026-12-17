---
page_title: "prisma-airs_iam_access_policy (Resource)"
subcategory: "Platform & Workspaces"
---

# prisma-airs_iam_access_policy Resource

`prisma-airs_iam_access_policy` manages a Strata Cloud Manager IAM access policy (`/iam/v1/access_policies`), granting a role to a principal on a workspace scope PRN, tenant root PRN, or explicit resource PRN. Available in provider v0.14.0 using published Go SDK v0.10.0.

## Example

```hcl
# Access policy: Grant a service account access to a workspace IAM scope.
resource "prisma-airs_workspace" "applications" {
  name             = "Application workspace"
  scope_name       = "tf_airs_apps_prod"
  scope_management = "managed"
}

resource "prisma-airs_iam_access_policy" "applications_admin" {
  principal  = var.service_account_principal
  role       = "superuser"
  scope_name = prisma-airs_workspace.applications.scope_name
}
```

Specify exactly one target attribute:

- `scope_name`: expands to `prn:<tsg_id>::::<scope_name>`.
- `tenant_root = true`: expands to the tenant root PRN `prn:<tsg_id>::::`.
- `resource`: explicit SCM IAM PRN string.

SCM IAM access policies do not support in-place updates; changing `principal`, `role`, or the target forces replacement. Deletion confirms remote absence before removing Terraform state.

## Import

```bash
terraform import prisma-airs_iam_access_policy.applications_admin '<policy-id>'
```

Import infers `scope_name` or `tenant_root = true` when the returned PRN matches the provider's configured `tsg_id`; otherwise it populates `resource` directly.

## Complete schema

See the [exact access policy schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_iam_access_policy/) and [access policy discovery](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/iam-access-policies/).

## Schema

### Attributes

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
