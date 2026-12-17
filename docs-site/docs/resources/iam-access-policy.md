# SCM IAM access policy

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

See the [exact access policy schema](../reference/generated/prisma-airs_iam_access_policy.md) and [access policy discovery](../data-sources/iam-access-policies.md).
