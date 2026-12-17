# SCM IAM access policy discovery

`prisma-airs_iam_access_policies` lists SCM IAM access policies (`/iam/v1/access_policies`) with optional server-side `role` and `principal` filters plus client-side `scope_name` PRN filtering.

```hcl
# Discovery: List access policies assigned to a workspace IAM scope.
data "prisma-airs_iam_access_policies" "applications" {
  role       = "superuser"
  scope_name = "tf_airs_apps_prod"
}
```

Results expose `items` and `total_count`.

See the [exact list schema](../reference/generated/prisma-airs_iam_access_policies.md) and [access policy resource](../resources/iam-access-policy.md).
