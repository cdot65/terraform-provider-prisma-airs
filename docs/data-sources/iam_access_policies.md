---
page_title: "prisma-airs_iam_access_policies (Data Source)"
subcategory: "Platform & Workspaces"
---

# prisma-airs_iam_access_policies Data Source

`prisma-airs_iam_access_policies` lists SCM IAM access policies (`/iam/v1/access_policies`) with optional server-side `role` and `principal` filters plus client-side `scope_name` PRN filtering.

```hcl
# Discovery: List access policies assigned to a workspace IAM scope.
data "prisma-airs_iam_access_policies" "applications" {
  role       = "superuser"
  scope_name = "tf_airs_apps_prod"
}
```

Results expose `items` and `total_count`.

See the [exact list schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_iam_access_policies/) and [access policy resource](https://cdot65.github.io/terraform-provider-prisma-airs/resources/iam-access-policy/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `items` | `list(object)` | computed | — | Matching SCM IAM access policies. |
| `principal` | `string` | optional | — | Optional principal email or identifier filter passed to the API. |
| `role` | `string` | optional | — | Optional SCM IAM role slug filter passed to the API. |
| `scope_name` | `string` | optional | — | Optional SCM IAM scope name filter matched against prn:<tsg_id>::::<scope_name>. |
| `total_count` | `number` | computed | — | Number of returned matching access policies. |

#### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `id` | `string` | computed | — | Access policy identifier. |
| `principal` | `string` | computed | — | Assigned principal. |
| `principal_display_name` | `string` | computed | — | Principal display name when reported. |
| `principal_type` | `string` | computed | — | Principal type when reported. |
| `resource` | `string` | computed | — | Target resource PRN. |
| `role` | `string` | computed | — | Assigned role slug. |
